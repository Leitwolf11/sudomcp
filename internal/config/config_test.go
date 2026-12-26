// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/config"
)

const (
	testUID          = 1000
	otherUID         = 2000
	testConfigOK     = `{"password":"Environment(TEST_PASS)","sudo":"/usr/bin/sudo"}`
	testEnvXDG       = "XDG_CONFIG_HOME"
	testEnvHome      = "HOME"
	testHomePath     = "/home/alice"
	testSudoPath     = "/usr/bin/sudo"
	testPassEnv      = "TEST_PASS"
	testRedactedText = "[REDACTED]"
	testKeyringPass  = "from-keyring"
)

func TestResolvePathXDGAndFallback(t *testing.T) {
	t.Parallel()

	path, err := config.ResolvePath(envMap(map[string]string{testEnvXDG: "/etc/xdg"}))
	if err != nil || path != "/etc/xdg/sudomcp/config.json" {
		t.Fatalf("unexpected XDG path: %q err=%v", path, err)
	}

	fallback, err := config.ResolvePath(envMap(map[string]string{
		testEnvXDG:  "relative/path",
		testEnvHome: testHomePath,
	}))
	if err != nil || fallback != "/home/alice/.config/sudomcp/config.json" {
		t.Fatalf("unexpected fallback path: %q err=%v", fallback, err)
	}

	assertResolvePathErr(t, nil)
	assertResolvePathErr(t, envMap(map[string]string{testEnvHome: "relative"}))
}

func TestParseJSONValidAndInvalid(t *testing.T) {
	t.Parallel()

	raw, err := config.ParseJSON([]byte(testConfigOK))
	if err != nil || raw.Sudo != testSudoPath {
		t.Fatalf("unexpected parsed config: %+v err=%v", raw, err)
	}

	for _, payload := range invalidJSONPayloads() {
		_, parseErr := config.ParseJSON([]byte(payload))
		if !errors.Is(parseErr, config.ErrInvalidConfig) {
			t.Fatalf("expected ErrInvalidConfig for %q, got %v", payload, parseErr)
		}
	}
}

type expectedSecret struct {
	envName string
	value   string
}

func TestResolvePasswordLiteralAndEnv(t *testing.T) {
	t.Parallel()

	assertPasswordResolved(
		t,
		"literal-example",
		nil,
		expectedSecret{value: "literal-example"},
	)

	lookup := envMap(map[string]string{testPassEnv: "Environment(NO_RECURSE)"})
	assertPasswordResolved(
		t,
		"Environment(TEST_PASS)",
		lookup,
		expectedSecret{envName: testPassEnv, value: "Environment(NO_RECURSE)"},
	)

	assertPasswordResolved(t, "Keyring(sudomcp)", nil, expectedSecret{value: testKeyringPass})

	assertPasswordErr(t, "", lookup)
	assertPasswordErr(t, "Keyring(sudomcp", lookup)
	assertPasswordErr(t, "Keyring()", lookup)
	assertPasswordErr(t, "Keyring(a b)", lookup)
	assertPasswordErr(t, "Keyring(other)", lookup)
	assertPasswordErr(t, "Environment(UNCLOSED", lookup)
	assertPasswordErr(t, "Environment(1BAD)", lookup)
	assertPasswordErr(t, "Environment(MISSING)", lookup)
	assertPasswordErr(t, "Environment(TEST_PASS)", nil)
}

func TestSecretRedactionAndClearing(t *testing.T) {
	t.Parallel()

	sec := config.NewSecret([]byte("example-value"))
	assertSecretRedacted(t, sec)
	assertSecretJSONRedacted(t, sec)

	sec.Clear()

	if !bytes.Equal(sec.Bytes(), make([]byte, len("example-value"))) {
		t.Fatal("expected zeroed bytes after Clear")
	}
}

func TestLoadAndCheckSuccessAndFailures(t *testing.T) {
	t.Parallel()

	sys := fakeValidSystem(testConfigOK)
	assertLoadSuccess(t, sys)
	assertStatus(t, config.Check(sys), true)

	sysMissingEnv := fakeValidSystem(testConfigOK)
	sysMissingEnv.LookupEnv = envMap(map[string]string{testEnvHome: testHomePath})
	assertStatus(t, config.Check(sysMissingEnv), false)
}

func assertPasswordResolved(
	t *testing.T,
	raw string,
	lookup func(string) (string, bool),
	want expectedSecret,
) {
	t.Helper()

	loaded, err := loadPassword(t, raw, lookup)
	if err != nil || loaded.SensitiveEnvName != want.envName ||
		string(loaded.Password.Bytes()) != want.value {
		t.Fatalf("password %q: env=%q err=%v", raw, loaded.SensitiveEnvName, err)
	}
}

func assertSecretRedacted(t *testing.T, sec config.Secret) {
	t.Helper()

	if sec.String() != testRedactedText || fmt.Sprintf("%#v", sec) != testRedactedText {
		t.Fatalf("secret leaked via formatting: %q", sec.String())
	}

	if sec.LogValue().String() != testRedactedText {
		t.Fatalf("secret leaked via slog: %v", sec.LogValue())
	}
}

func assertSecretJSONRedacted(t *testing.T, sec config.Secret) {
	t.Helper()

	encoded, err := json.Marshal(sec)
	if err != nil || string(encoded) != `"[REDACTED]"` {
		t.Fatalf("unexpected JSON marshal: %s err=%v", encoded, err)
	}
}

func assertLoadSuccess(t *testing.T, sys config.System) {
	t.Helper()

	loaded, err := config.Load(sys)
	if err != nil || loaded.SudoPath != testSudoPath || loaded.SensitiveEnvName != testPassEnv {
		t.Fatalf("unexpected Load result: %+v err=%v", loaded, err)
	}
}

func assertStatus(t *testing.T, status config.Status, wantValid bool) {
	t.Helper()

	if status.ConfigValid != wantValid || !status.SudoAvailable {
		t.Fatalf("got status %+v, want valid=%v sudo=true", status, wantValid)
	}
}

func invalidJSONPayloads() []string {
	return []string{
		``,
		`[]`,
		`{"password":123}`,
		`{"password":"x","unknown":"y"}`,
		`{"password":"a","password":"b"}`,
		`{"password":"a","sudo":"/usr/bin/sudo","sudo":"/bin/sudo"}`,
		`{"timeout":5}`,
		`{"timeout":"5m","timeout":"6m"}`,
		`{"password":"a"} {"extra":1}`,
		`{"password":"a"`,
		strings.Repeat(" ", config.MaxConfigBytes+1),
	}
}

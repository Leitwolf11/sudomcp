// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/config"
)

const errFakeIO = fakeError("simulated io error")

type fakeError string

func (e fakeError) Error() string {
	return string(e)
}

type failingReader struct {
	readErr  error
	closeErr error
}

func (f failingReader) Read([]byte) (int, error) {
	return 0, f.readErr
}

func (f failingReader) Close() error {
	return f.closeErr
}

func TestDefaultSystemRealFilesAndErrors(t *testing.T) {
	t.Parallel()

	tmp := writeRealConfigFile(t, `{"password":"literal-example","sudo":"/usr/bin/true"}`)
	sys := config.DefaultSystem()
	sys.LookupEnv = envMap(map[string]string{testEnvXDG: tmp})

	loaded, err := config.Load(sys)
	if err != nil || loaded.SudoPath == "" {
		t.Fatalf("expected DefaultSystem Load to succeed, got %+v err=%v", loaded, err)
	}

	assertStatus(t, config.Check(sys), true)
}

func TestLoadRejectsNilHooksAndIOFailures(t *testing.T) {
	t.Parallel()

	nilSys := config.System{LookupEnv: envMap(map[string]string{testEnvHome: "/home/a"})}
	assertLoadErr(t, nilSys, config.ErrUnsafePath)

	noOpen := fakeValidSystem(testConfigOK)
	noOpen.OpenNoFollow = nil
	assertLoadErr(t, noOpen, config.ErrUnsafePath)

	assertLoadErr(t, withDirMeta(config.RequiredFilePerm, testUID), config.ErrUnsafePath)
	assertLoadErr(
		t,
		withFileMeta(fs.ModeDir|config.RequiredFilePerm, testUID, 1),
		config.ErrUnsafePath,
	)
}

func TestLoadRejectsOversizedAndReadCloseErrors(t *testing.T) {
	t.Parallel()

	assertLoadErr(
		t,
		withFileMeta(config.RequiredFilePerm, testUID, config.MaxConfigBytes+1),
		config.ErrInvalidConfig,
	)

	bigStream := fakeValidSystem(strings.Repeat("x", config.MaxConfigBytes+2))
	assertLoadErr(t, bigStream, config.ErrInvalidConfig)

	assertLoadErr(t, withReader(failingReader{readErr: errFakeIO}), config.ErrConfigIO)
	assertLoadErr(
		t,
		withReader(failingReader{readErr: io.EOF, closeErr: errFakeIO}),
		config.ErrConfigIO,
	)
}

func TestResolveSudoEdgeErrors(t *testing.T) {
	t.Parallel()

	noLookPath := fakeValidSystem(testConfigOK)
	noLookPath.LookPath = nil
	assertSudoErr(t, "", noLookPath)

	relLookPath := fakeValidSystem(testConfigOK)
	relLookPath.LookPath = func(string) (string, error) { return "sudo", nil }
	assertSudoErr(t, "", relLookPath)

	failLookPath := fakeValidSystem(testConfigOK)
	failLookPath.LookPath = func(string) (string, error) { return "", errFakeIO }
	assertSudoErr(t, "", failLookPath)

	assertSudoEvalErrors(t)
	assertSudoStatErrors(t)
}

func TestCheckWithInvalidPasswordSpecAndMissingEnv(t *testing.T) {
	t.Parallel()

	badSpec := fakeValidSystem(`{"password":"Environment(1BAD)","sudo":"/usr/bin/sudo"}`)
	assertStatus(t, config.Check(badSpec), false)

	nilLookup := fakeValidSystem(testConfigOK)
	nilLookup.LookupEnv = nil

	emptyStatus := config.Check(nilLookup)
	if emptyStatus.ConfigValid || emptyStatus.ConfigPath != "" {
		t.Fatalf("unexpected nil lookup status: %+v", emptyStatus)
	}

	assertAdditionalConfigFailures(t, badSpec)
}

func writeRealConfigFile(t *testing.T, payload string) string {
	t.Helper()

	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, "sudomcp")

	if err := os.Mkdir(cfgDir, config.RequiredDirPerm); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	cfgFile := filepath.Join(cfgDir, "config.json")
	if err := os.WriteFile(cfgFile, []byte(payload), config.RequiredFilePerm); err != nil {
		t.Fatalf("write config failed: %v", err)
	}

	return tmp
}

func assertSudoEvalErrors(t *testing.T) {
	t.Helper()

	noEval := fakeValidSystem(testConfigOK)
	noEval.EvalSymlinks = nil
	assertSudoErr(t, testSudoPath, noEval)

	badEval := fakeValidSystem(testConfigOK)
	badEval.EvalSymlinks = func(string) (string, error) { return "", errFakeIO }
	assertSudoErr(t, testSudoPath, badEval)

	relEval := fakeValidSystem(testConfigOK)
	relEval.EvalSymlinks = func(string) (string, error) { return "rel/sudo", nil }
	assertSudoErr(t, testSudoPath, relEval)
}

func assertSudoStatErrors(t *testing.T) {
	t.Helper()

	noStat := fakeValidSystem(testConfigOK)
	noStat.Stat = nil
	assertSudoErr(t, testSudoPath, noStat)

	failStat := fakeValidSystem(testConfigOK)
	failStat.Stat = func(string) (config.FileMeta, error) { return config.FileMeta{}, errFakeIO }
	assertSudoErr(t, testSudoPath, failStat)

	assertSudoErr(t, testSudoPath, withSudoMeta(fs.ModeDir|0o755, 0))
}

func assertAdditionalConfigFailures(t *testing.T, badSpec config.System) {
	t.Helper()

	if _, err := config.Load(badSpec); !errors.Is(err, config.ErrInvalidPassword) {
		t.Fatalf("expected ErrInvalidPassword, got %v", err)
	}

	assertLoadErr(t, fakeValidSystem(`not-json`), config.ErrInvalidConfig)
	assertLoadErr(t, fakeValidSystem(`{"password":"example","sudo":"rel"}`), config.ErrInvalidSudo)
	assertLoadErr(t, withFileMeta(config.RequiredFilePerm, otherUID, 10), config.ErrUnsafePath)

	missingSys := config.DefaultSystem()
	missingSys.LookupEnv = envMap(map[string]string{testEnvXDG: t.TempDir()})
	missingSys.ReadKeyring = fakeKeyring
	assertDefaults(t, missingSys)
}

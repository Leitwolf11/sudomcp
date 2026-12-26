// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"testing"
	"time"

	"github.com/leitwolf11/sudomcp/internal/config"
)

func TestTimeoutSetting(t *testing.T) {
	t.Parallel()

	loaded, err := config.Load(fakeValidSystem(`{"timeout":"45m"}`))
	if err != nil || loaded.Timeout != 45*time.Minute {
		t.Fatalf("timeout = %v, err = %v", loaded.Timeout, err)
	}

	for _, bad := range []string{"soon", "0s", "-5m", "999ms", "25h"} {
		assertLoadErr(t, fakeValidSystem(`{"timeout":"`+bad+`"}`), config.ErrInvalidConfig)
	}
}

func TestUntrustedConfigNeverFallsBackToDefaults(t *testing.T) {
	t.Parallel()

	assertLoadErr(t, withDirMeta(0o755, testUID), config.ErrUnsafePath)
	assertLoadErr(t, withFileMeta(0o644, testUID, 1), config.ErrUnsafePath)
}

func TestInspectDoesNotReadThePassword(t *testing.T) {
	t.Parallel()

	sys := fakeValidSystem(`{}`)
	sys.ReadKeyring = func(string) (string, error) {
		t.Error("the keyring was read")

		return "", errFakeIO
	}

	settings, err := config.Inspect(sys)
	if err != nil || settings.PasswordSource != config.SourceKeyring ||
		settings.PasswordName != "sudomcp" {
		t.Fatalf("settings = %+v, err = %v", settings, err)
	}

	if status := config.Check(sys); !status.ConfigValid || !status.ConfigFileFound {
		t.Fatalf("status = %+v", status)
	}
}

func assertDefaults(t *testing.T, sys config.System) {
	t.Helper()

	loaded, err := config.Load(sys)
	if err != nil || string(loaded.Password.Bytes()) != testKeyringPass || loaded.Timeout != 0 {
		t.Fatalf("defaults: %+v, err = %v", loaded, err)
	}

	if status := config.Check(sys); !status.ConfigValid || status.ConfigFileFound {
		t.Fatalf("status without a file = %+v", status)
	}
}

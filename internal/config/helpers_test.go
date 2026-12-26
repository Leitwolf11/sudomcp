// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/config"
)

func envMap(values map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		val, ok := values[key]

		return val, ok
	}
}

func fakeValidSystem(payload string) config.System {
	return config.System{
		LookupEnv: envMap(map[string]string{
			testEnvHome: testHomePath,
			testPassEnv: "placeholder-credential",
		}),
		LookPath:     func(string) (string, error) { return testSudoPath, nil },
		GetEUID:      func() int { return testUID },
		Lstat:        validDirStat,
		Stat:         validSudoStat,
		EvalSymlinks: func(path string) (string, error) { return path, nil },
		OpenNoFollow: openPayload(payload),
		ReadKeyring:  fakeKeyring,
	}
}

func fakeKeyring(name string) (string, error) {
	if name != "sudomcp" {
		return "", errFakeIO
	}

	return testKeyringPass, nil
}

func loadPassword(
	t *testing.T,
	raw string,
	lookup func(string) (string, bool),
) (config.Loaded, error) {
	t.Helper()

	payload, err := json.Marshal(map[string]string{"password": raw})
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	sys := fakeValidSystem(string(payload))
	sys.LookupEnv = func(key string) (string, bool) {
		if key == testEnvHome || lookup == nil {
			return testHomePath, key == testEnvHome
		}

		return lookup(key)
	}

	return config.Load(sys)
}

func validDirStat(string) (config.FileMeta, error) {
	return config.FileMeta{Mode: fs.ModeDir | config.RequiredDirPerm, UID: testUID}, nil
}

func validSudoStat(string) (config.FileMeta, error) {
	return config.FileMeta{Mode: 0o4755, UID: 0}, nil
}

func openPayload(payload string) func(string) (config.OpenedFile, error) {
	return func(string) (config.OpenedFile, error) {
		return config.OpenedFile{
			Reader: io.NopCloser(strings.NewReader(payload)),
			Meta: config.FileMeta{
				Mode: config.RequiredFilePerm,
				UID:  testUID,
				Size: int64(len(payload)),
			},
		}, nil
	}
}

func withDirMeta(mode fs.FileMode, uid uint32) config.System {
	sys := fakeValidSystem(testConfigOK)
	sys.Lstat = staticMeta(mode, uid)

	return sys
}

func withSudoMeta(mode fs.FileMode, uid uint32) config.System {
	sys := fakeValidSystem(testConfigOK)
	sys.Stat = staticMeta(mode, uid)

	return sys
}

func staticMeta(mode fs.FileMode, uid uint32) func(string) (config.FileMeta, error) {
	return func(string) (config.FileMeta, error) {
		return config.FileMeta{Mode: mode, UID: uid}, nil
	}
}

func withFileMeta(mode fs.FileMode, uid uint32, size int64) config.System {
	sys := fakeValidSystem(testConfigOK)
	sys.OpenNoFollow = func(string) (config.OpenedFile, error) {
		return config.OpenedFile{
			Reader: io.NopCloser(strings.NewReader(testConfigOK)),
			Meta:   config.FileMeta{Mode: mode, UID: uid, Size: size},
		}, nil
	}

	return sys
}

func withReader(reader io.ReadCloser) config.System {
	sys := fakeValidSystem(testConfigOK)
	sys.OpenNoFollow = func(string) (config.OpenedFile, error) {
		return config.OpenedFile{
			Reader: reader,
			Meta:   config.FileMeta{Mode: config.RequiredFilePerm, UID: testUID, Size: 1},
		}, nil
	}

	return sys
}

func assertResolvePathErr(t *testing.T, lookup func(string) (string, bool)) {
	t.Helper()

	if _, err := config.ResolvePath(lookup); !errors.Is(err, config.ErrUnsafePath) {
		t.Fatalf("expected ErrUnsafePath, got %v", err)
	}
}

func assertPasswordErr(t *testing.T, raw string, lookup func(string) (string, bool)) {
	t.Helper()

	if _, err := loadPassword(t, raw, lookup); !errors.Is(err, config.ErrInvalidPassword) {
		t.Fatalf("password %q: got %v, want ErrInvalidPassword", raw, err)
	}
}

func assertLoadErr(t *testing.T, sys config.System, wantErr error) {
	t.Helper()

	if _, err := config.Load(sys); !errors.Is(err, wantErr) {
		t.Fatalf("Load error = %v, want %v", err, wantErr)
	}
}

func assertSudoErr(t *testing.T, path string, sys config.System) {
	t.Helper()

	if _, err := config.ResolveSudoPath(path, sys); !errors.Is(err, config.ErrInvalidSudo) {
		t.Fatalf("expected ErrInvalidSudo for %q, got %v", path, err)
	}
}

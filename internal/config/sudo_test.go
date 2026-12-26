// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/config"
)

const (
	unsafeDirPerm  fs.FileMode = 0o755
	unsafeFilePerm fs.FileMode = 0o644
	writableSudo   fs.FileMode = 0o775
	nonExecSudo    fs.FileMode = 0o644
	errMissingDir              = fakeError("missing")
)

func TestLoadRejectsUnsafeDirAndFilePerms(t *testing.T) {
	t.Parallel()

	assertLoadErr(t, withDirMeta(fs.ModeDir|unsafeDirPerm, testUID), config.ErrUnsafePath)
	assertLoadErr(t, withDirMeta(fs.ModeDir|config.RequiredDirPerm, otherUID), config.ErrUnsafePath)
	assertLoadErr(
		t,
		withFileMeta(unsafeFilePerm, testUID, int64(len(testConfigOK))),
		config.ErrUnsafePath,
	)
}

func TestLoadRejectsSymlinkWithDefaultSystem(t *testing.T) {
	t.Parallel()

	tmp := createSymlinkedConfig(t)
	sys := config.DefaultSystem()
	sys.LookupEnv = envMap(map[string]string{testEnvXDG: tmp})

	assertLoadErr(t, sys, config.ErrUnsafePath)
}

func TestResolveSudoPathValidation(t *testing.T) {
	t.Parallel()

	validSys := fakeValidSystem(testConfigOK)

	resolved, err := config.ResolveSudoPath("", validSys)
	if err != nil || resolved != testSudoPath {
		t.Fatalf("expected %s, got %q err=%v", testSudoPath, resolved, err)
	}

	assertSudoErr(t, "relative/sudo", validSys)
	assertSudoErr(t, testSudoPath, withSudoMeta(0o755, testUID))
	assertSudoErr(t, testSudoPath, withSudoMeta(writableSudo, 0))
	assertSudoErr(t, testSudoPath, withSudoMeta(nonExecSudo, 0))
}

func TestCheckFallbackWhenConfigMissing(t *testing.T) {
	t.Parallel()

	sys := fakeValidSystem(testConfigOK)
	sys.Lstat = func(string) (config.FileMeta, error) {
		return config.FileMeta{}, errMissingDir
	}

	assertStatus(t, config.Check(sys), false)
}

func createSymlinkedConfig(t *testing.T) string {
	t.Helper()

	tmp := t.TempDir()
	cfgDir := filepath.Join(tmp, "sudomcp")

	if err := os.Mkdir(cfgDir, config.RequiredDirPerm); err != nil {
		t.Fatalf("mkdir failed: %v", err)
	}

	target := filepath.Join(tmp, "target.json")
	if err := os.WriteFile(target, []byte(testConfigOK), config.RequiredFilePerm); err != nil {
		t.Fatalf("write target failed: %v", err)
	}

	if err := os.Symlink(target, filepath.Join(cfgDir, "config.json")); err != nil {
		t.Fatalf("symlink failed: %v", err)
	}

	return tmp
}

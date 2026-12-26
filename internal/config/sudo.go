// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

const (
	sudoBinaryName  = "sudo"
	rootUID         = uint32(0)
	execPermMask    = fs.FileMode(0o111)
	unsafeWriteMask = fs.FileMode(0o022)
)

// ResolveSudoPath resolves and validates the sudo executable path.
func ResolveSudoPath(configured string, sys System) (string, error) {
	candidate, err := selectSudoCandidate(configured, sys)
	if err != nil {
		return "", err
	}

	return validateSudoBinary(candidate, sys)
}

func selectSudoCandidate(configured string, sys System) (string, error) {
	if configured != "" {
		return validateConfiguredSudo(configured)
	}

	return lookupSudoInPath(sys)
}

func validateConfiguredSudo(configured string) (string, error) {
	if err := validation.ValidateAbsolutePath(configured); err != nil {
		return "", fmt.Errorf("%w: configured sudo path must be absolute", ErrInvalidSudo)
	}

	return configured, nil
}

func lookupSudoInPath(sys System) (string, error) {
	if sys.LookPath == nil {
		return "", fmt.Errorf("%w: executable lookup unavailable", ErrInvalidSudo)
	}

	found, err := sys.LookPath(sudoBinaryName)
	if err != nil {
		return "", fmt.Errorf("%w: sudo executable not found in PATH", ErrInvalidSudo)
	}

	if err := validation.ValidateAbsolutePath(found); err != nil {
		return "", fmt.Errorf("%w: resolved sudo path is not absolute", ErrInvalidSudo)
	}

	return found, nil
}

func validateSudoBinary(candidate string, sys System) (string, error) {
	resolved, err := resolveSudoSymlink(candidate, sys)
	if err != nil {
		return "", err
	}

	if err := verifySudoMetadata(resolved, sys); err != nil {
		return "", err
	}

	return resolved, nil
}

func resolveSudoSymlink(candidate string, sys System) (string, error) {
	if sys.EvalSymlinks == nil {
		return "", fmt.Errorf("%w: symlink resolution unavailable", ErrInvalidSudo)
	}

	resolved, err := sys.EvalSymlinks(candidate)
	if err != nil {
		return "", fmt.Errorf("%w: failed to resolve sudo path", ErrInvalidSudo)
	}

	if err := validation.ValidateAbsolutePath(resolved); err != nil {
		return "", fmt.Errorf("%w: resolved sudo target is invalid", ErrInvalidSudo)
	}

	return filepath.Clean(resolved), nil
}

func verifySudoMetadata(resolved string, sys System) error {
	if sys.Stat == nil {
		return fmt.Errorf("%w: stat unavailable", ErrInvalidSudo)
	}

	meta, err := sys.Stat(resolved)
	if err != nil {
		return fmt.Errorf("%w: cannot inspect sudo executable", ErrInvalidSudo)
	}

	return checkSudoFileMeta(meta)
}

func checkSudoFileMeta(meta FileMeta) error {
	if !meta.Mode.IsRegular() {
		return fmt.Errorf("%w: sudo path is not a regular file", ErrInvalidSudo)
	}

	if meta.UID != rootUID {
		return fmt.Errorf("%w: sudo executable must be owned by root", ErrInvalidSudo)
	}

	return checkSudoPerms(meta.Mode)
}

func checkSudoPerms(mode fs.FileMode) error {
	if mode.Perm()&execPermMask == 0 {
		return fmt.Errorf("%w: sudo path is not executable", ErrInvalidSudo)
	}

	if mode.Perm()&unsafeWriteMask != 0 {
		return fmt.Errorf(
			"%w: sudo executable must not be group- or world-writable",
			ErrInvalidSudo,
		)
	}

	return nil
}

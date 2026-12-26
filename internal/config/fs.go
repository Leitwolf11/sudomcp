// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"fmt"
	"io"
	"io/fs"
	"path/filepath"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

func resolveBaseDir(lookupEnv func(string) (string, bool)) (string, error) {
	if xdg, ok := lookupEnv(envXDGConfig); ok && isAbsoluteBase(xdg) {
		return filepath.Clean(xdg), nil
	}

	home, ok := lookupEnv(envHome)
	if !ok || !isAbsoluteBase(home) {
		return "", fmt.Errorf("%w: HOME must be an absolute path", ErrUnsafePath)
	}

	return filepath.Join(filepath.Clean(home), fallbackSubdir), nil
}

func isAbsoluteBase(value string) bool {
	return value != "" && validation.ValidateAbsolutePath(filepath.Clean(value)) == nil
}

func readSecureConfigFile(cfgPath string, sys System) ([]byte, error) {
	if err := validateConfigDir(filepath.Dir(cfgPath), sys); err != nil {
		return nil, err
	}

	opened, err := openConfigFile(cfgPath, sys)
	if err != nil {
		return nil, err
	}

	return readAndClose(opened, sys)
}

func readAndClose(opened OpenedFile, sys System) ([]byte, error) {
	data, readErr := validateAndReadFile(opened, sys)
	closeErr := opened.Reader.Close()

	if readErr != nil {
		return nil, readErr
	}

	if closeErr != nil {
		return nil, wrapError(ErrConfigIO, closeErr)
	}

	return data, nil
}

func validateConfigDir(dirPath string, sys System) error {
	if sys.Lstat == nil || sys.GetEUID == nil {
		return fmt.Errorf("%w: filesystem inspection unavailable", ErrUnsafePath)
	}

	meta, err := sys.Lstat(dirPath)
	if err != nil {
		return fmt.Errorf("%w: cannot inspect config directory: %w", ErrUnsafePath, err)
	}

	return checkDirMeta(meta, sys.GetEUID())
}

func checkDirMeta(meta FileMeta, euid int) error {
	if meta.Mode&fs.ModeSymlink != 0 || !meta.Mode.IsDir() {
		return fmt.Errorf("%w: config directory must be a real directory", ErrUnsafePath)
	}

	if err := checkOwner(meta.UID, euid); err != nil {
		return err
	}

	if meta.Mode.Perm() != RequiredDirPerm {
		return fmt.Errorf("%w: config directory permissions must be 0700", ErrUnsafePath)
	}

	return nil
}

func openConfigFile(cfgPath string, sys System) (OpenedFile, error) {
	if sys.OpenNoFollow == nil || sys.GetEUID == nil {
		return OpenedFile{}, fmt.Errorf("%w: file open unavailable", ErrUnsafePath)
	}

	return sys.OpenNoFollow(cfgPath)
}

func validateAndReadFile(opened OpenedFile, sys System) ([]byte, error) {
	if err := checkFileMeta(opened.Meta, sys.GetEUID()); err != nil {
		return nil, err
	}

	return readBounded(opened.Reader)
}

func checkFileMeta(meta FileMeta, euid int) error {
	if !meta.Mode.IsRegular() {
		return fmt.Errorf("%w: config file must be a regular file", ErrUnsafePath)
	}

	if err := checkOwner(meta.UID, euid); err != nil {
		return err
	}

	return checkFilePermAndSize(meta)
}

func checkFilePermAndSize(meta FileMeta) error {
	if meta.Mode.Perm() != RequiredFilePerm {
		return fmt.Errorf("%w: config file permissions must be 0600", ErrUnsafePath)
	}

	if meta.Size > MaxConfigBytes {
		return fmt.Errorf("%w: config file exceeds %d bytes", ErrInvalidConfig, MaxConfigBytes)
	}

	return nil
}

func checkOwner(fileUID uint32, euid int) error {
	if euid < 0 || int64(fileUID) != int64(euid) {
		return fmt.Errorf("%w: configuration ownership mismatch", ErrUnsafePath)
	}

	return nil
}

func readBounded(reader io.Reader) ([]byte, error) {
	limited := io.LimitReader(reader, MaxConfigBytes+readExtraByte)

	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, wrapError(ErrConfigIO, err)
	}

	if len(data) > MaxConfigBytes {
		return nil, fmt.Errorf("%w: config file exceeds %d bytes", ErrInvalidConfig, MaxConfigBytes)
	}

	return data, nil
}

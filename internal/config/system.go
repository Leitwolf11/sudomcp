// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"github.com/leitwolf11/sudomcp/internal/keyring"
)

// FileMeta captures ownership, permissions, and size for a filesystem entry.
type FileMeta struct {
	Size int64
	Mode fs.FileMode
	UID  uint32
}

// OpenedFile pairs a bounded reader with metadata from the opened descriptor.
type OpenedFile struct {
	Reader io.ReadCloser
	Meta   FileMeta
}

// System abstracts Linux OS calls for deterministic, non-privileged testing.
type System struct {
	LookupEnv    func(string) (string, bool)
	LookPath     func(string) (string, error)
	GetEUID      func() int
	Lstat        func(string) (FileMeta, error)
	Stat         func(string) (FileMeta, error)
	EvalSymlinks func(string) (string, error)
	OpenNoFollow func(string) (OpenedFile, error)
	// ReadKeyring returns the password stored under a name.
	ReadKeyring func(string) (string, error)
}

// DefaultSystem returns a System backed by the real Linux operating system.
func DefaultSystem() System {
	return System{
		LookupEnv:    os.LookupEnv,
		LookPath:     exec.LookPath,
		GetEUID:      os.Geteuid,
		Lstat:        osLstatMeta,
		Stat:         osStatMeta,
		EvalSymlinks: filepath.EvalSymlinks,
		OpenNoFollow: osOpenNoFollow,
		ReadKeyring:  keyring.Get,
	}
}

func osLstatMeta(path string) (FileMeta, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return FileMeta{}, wrapError(ErrConfigIO, err)
	}

	return extractFileMeta(info)
}

func osStatMeta(path string) (FileMeta, error) {
	info, err := os.Stat(path)
	if err != nil {
		return FileMeta{}, wrapError(ErrConfigIO, err)
	}

	return extractFileMeta(info)
}

func osOpenNoFollow(path string) (OpenedFile, error) {
	file, err := os.OpenFile(filepath.Clean(path), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if err != nil {
		return OpenedFile{}, classifyOpenError(err)
	}

	return buildOpenedFile(file)
}

func buildOpenedFile(file *os.File) (OpenedFile, error) {
	info, err := file.Stat()
	if err != nil {
		return OpenedFile{}, closeWithError(file, wrapError(ErrConfigIO, err))
	}

	meta, err := extractFileMeta(info)
	if err != nil {
		return OpenedFile{}, closeWithError(file, err)
	}

	return OpenedFile{Reader: file, Meta: meta}, nil
}

func closeWithError(closer io.Closer, cause error) error {
	if closeErr := closer.Close(); closeErr != nil {
		return errors.Join(cause, closeErr)
	}

	return cause
}

func classifyOpenError(err error) error {
	if errors.Is(err, syscall.ELOOP) {
		return fmt.Errorf("%w: symbolic link rejected", ErrUnsafePath)
	}

	return wrapError(ErrConfigIO, err)
}

func extractFileMeta(info fs.FileInfo) (FileMeta, error) {
	stat, ok := info.Sys().(*syscall.Stat_t)
	if !ok {
		return FileMeta{}, fmt.Errorf("%w: missing Linux stat metadata", ErrConfigIO)
	}

	return FileMeta{
		Size: info.Size(),
		Mode: info.Mode(),
		UID:  stat.Uid,
	}, nil
}

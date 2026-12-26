// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package validation validates untrusted commands, arguments, paths, and identifiers.
package validation

import (
	"fmt"
	"path/filepath"
	"strings"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrInvalidCommand indicates that a requested command name or path is invalid.
	ErrInvalidCommand sentinelError = "invalid command"
	// ErrInvalidArgument indicates that a command argument violates validation rules.
	ErrInvalidArgument sentinelError = "invalid argument"
	// ErrInvalidEnvName indicates that an environment variable name is invalid.
	ErrInvalidEnvName sentinelError = "invalid environment variable name"
	// ErrInvalidKeyringName indicates that the name of a keyring entry is invalid.
	ErrInvalidKeyringName sentinelError = "invalid keyring name"
	// ErrInvalidPath indicates that a filesystem path violates validation rules.
	ErrInvalidPath sentinelError = "invalid path"

	// MaxCommandBytes bounds the length of a command string.
	MaxCommandBytes = 4096
	// MaxArgs bounds the number of arguments passed to a command.
	MaxArgs = 256
	// MaxArgBytes bounds the length of each command argument.
	MaxArgBytes = 4096
	// MaxEnvNameBytes bounds the length of an environment variable identifier.
	MaxEnvNameBytes = 256
	// MaxKeyringNameBytes bounds the length of the name of a keyring entry.
	MaxKeyringNameBytes = 128

	asciiSpace = 0x20
	asciiDel   = 0x7f
)

// CommandRequest holds an untrusted command and its separate argument list.
type CommandRequest struct {
	Command string
	Args    []string
}

// ValidateCommand validates the command executable and all arguments.
func ValidateCommand(req CommandRequest) error {
	if err := validateCommandName(req.Command); err != nil {
		return err
	}

	return validateArgs(req.Args)
}

// ValidateEnvName validates a POSIX environment variable identifier.
func ValidateEnvName(name string) error {
	if err := checkEnvLength(name); err != nil {
		return err
	}

	if !isEnvStartByte(name[0]) {
		return fmt.Errorf("%w: must start with an ASCII letter or underscore", ErrInvalidEnvName)
	}

	return validateEnvTail(name[1:])
}

// ValidateAbsolutePath validates that path is clean, absolute, and safe.
func ValidateAbsolutePath(path string) error {
	if err := checkPathBasics(path); err != nil {
		return err
	}

	return checkNormalizedAbsPath(path)
}

func checkEnvLength(name string) error {
	if name == "" {
		return fmt.Errorf("%w: must not be empty", ErrInvalidEnvName)
	}

	if len(name) > MaxEnvNameBytes {
		return fmt.Errorf("%w: exceeds %d bytes", ErrInvalidEnvName, MaxEnvNameBytes)
	}

	return nil
}

func checkNormalizedAbsPath(path string) error {
	if !filepath.IsAbs(path) {
		return fmt.Errorf("%w: must be an absolute path", ErrInvalidPath)
	}

	if filepath.Clean(path) != path {
		return fmt.Errorf("%w: must be a normalized path without traversal", ErrInvalidPath)
	}

	return nil
}

func validateCommandName(command string) error {
	if err := checkCommandBounds(command); err != nil {
		return err
	}

	if hasDisallowedCommandChar(command) {
		return fmt.Errorf("%w: contains disallowed character", ErrInvalidCommand)
	}

	return checkCommandPath(command)
}

func checkCommandBounds(command string) error {
	if command == "" {
		return fmt.Errorf("%w: command must not be empty", ErrInvalidCommand)
	}

	if len(command) > MaxCommandBytes {
		return fmt.Errorf("%w: exceeds %d bytes", ErrInvalidCommand, MaxCommandBytes)
	}

	return checkCommandTrimmed(command)
}

func checkCommandTrimmed(command string) error {
	if strings.TrimSpace(command) != command {
		return fmt.Errorf("%w: must not have leading or trailing whitespace", ErrInvalidCommand)
	}

	return nil
}

func checkCommandPath(command string) error {
	if strings.Contains(command, "/") {
		return checkSlashCommand(command)
	}

	return checkDotCommand(command)
}

func checkDotCommand(command string) error {
	if command == "." || command == ".." {
		return fmt.Errorf("%w: dot segments are not allowed", ErrInvalidCommand)
	}

	return nil
}

func checkSlashCommand(command string) error {
	if !filepath.IsAbs(command) {
		return fmt.Errorf("%w: path commands must be absolute", ErrInvalidCommand)
	}

	if filepath.Clean(command) != command {
		return fmt.Errorf("%w: path command must be normalized", ErrInvalidCommand)
	}

	return nil
}

func validateArgs(args []string) error {
	if len(args) > MaxArgs {
		return fmt.Errorf("%w: exceeds maximum of %d arguments", ErrInvalidArgument, MaxArgs)
	}

	for i, arg := range args {
		if err := validateArg(i, arg); err != nil {
			return err
		}
	}

	return nil
}

func validateArg(index int, arg string) error {
	if len(arg) > MaxArgBytes {
		return fmt.Errorf(
			"%w: argument %d exceeds %d bytes",
			ErrInvalidArgument,
			index,
			MaxArgBytes,
		)
	}

	if strings.IndexByte(arg, 0) >= 0 {
		return fmt.Errorf("%w: argument %d contains NUL byte", ErrInvalidArgument, index)
	}

	return nil
}

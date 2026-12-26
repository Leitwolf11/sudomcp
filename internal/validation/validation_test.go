// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package validation_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

const testEchoCmd = "echo"

type invalidNameCase struct {
	name string
	cmd  string
}

func TestValidateCommandValid(t *testing.T) {
	t.Parallel()

	cases := []validation.CommandRequest{
		{Command: "pacman", Args: []string{"-S", "firefox"}},
		{Command: "/usr/bin/systemctl", Args: []string{"status", "sshd"}},
		{Command: "uname", Args: nil},
	}

	for _, req := range cases {
		t.Run(req.Command, func(t *testing.T) {
			t.Parallel()
			assertValidCommand(t, req)
		})
	}
}

func TestValidateCommandInvalidNames(t *testing.T) {
	t.Parallel()

	for _, tc := range invalidCommandCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := validation.CommandRequest{Command: tc.cmd}
			assertInvalidCommand(t, req, validation.ErrInvalidCommand)
		})
	}
}

func TestValidateCommandInvalidArgs(t *testing.T) {
	t.Parallel()

	tooMany := make([]string, validation.MaxArgs+1)
	assertInvalidCommand(
		t,
		validation.CommandRequest{Command: testEchoCmd, Args: tooMany},
		validation.ErrInvalidArgument,
	)

	tooLong := []string{strings.Repeat("b", validation.MaxArgBytes+1)}
	assertInvalidCommand(
		t,
		validation.CommandRequest{Command: testEchoCmd, Args: tooLong},
		validation.ErrInvalidArgument,
	)

	nulArg := []string{"ok", "bad\x00arg"}
	assertInvalidCommand(
		t,
		validation.CommandRequest{Command: testEchoCmd, Args: nulArg},
		validation.ErrInvalidArgument,
	)
}

func TestValidateEnvNameValid(t *testing.T) {
	t.Parallel()

	for _, name := range []string{"SUDO_PASSWORD", "_PRIVATE_1", "a", "A9_z"} {
		if err := validation.ValidateEnvName(name); err != nil {
			t.Fatalf("expected valid env name %q, got %v", name, err)
		}
	}
}

func TestValidateEnvNameInvalid(t *testing.T) {
	t.Parallel()

	invalid := []string{
		"",
		"1ABC",
		"BAD-NAME",
		"BAD NAME",
		strings.Repeat("A", validation.MaxEnvNameBytes+1),
	}

	for _, name := range invalid {
		err := validation.ValidateEnvName(name)
		if !errors.Is(err, validation.ErrInvalidEnvName) {
			t.Fatalf("expected ErrInvalidEnvName for %q, got %v", name, err)
		}
	}
}

func TestValidateAbsolutePath(t *testing.T) {
	t.Parallel()

	if err := validation.ValidateAbsolutePath("/usr/bin/sudo"); err != nil {
		t.Fatalf("expected valid path, got %v", err)
	}

	invalid := []string{
		"",
		strings.Repeat("/a", validation.MaxCommandBytes),
		"/usr/bin/su\x00do",
		"usr/bin/sudo",
		"/usr/bin/../bin/sudo",
	}

	for _, path := range invalid {
		err := validation.ValidateAbsolutePath(path)
		if !errors.Is(err, validation.ErrInvalidPath) {
			t.Fatalf("expected ErrInvalidPath for %q, got %v", path, err)
		}
	}
}

func invalidCommandCases() []invalidNameCase {
	return []invalidNameCase{
		{name: "empty", cmd: ""},
		{name: "oversized", cmd: strings.Repeat("a", validation.MaxCommandBytes+1)},
		{name: "whitespace", cmd: " pacman"},
		{name: "shell-chain", cmd: "ls;id"},
		{name: "control-char", cmd: "ls\x00"},
		{name: "dot", cmd: "."},
		{name: "dotdot", cmd: ".."},
		{name: "relative-slash", cmd: "./bin/tool"},
		{name: "unnormalized-abs", cmd: "/usr/bin/../sbin/tool"},
	}
}

func assertValidCommand(t *testing.T, req validation.CommandRequest) {
	t.Helper()

	if err := validation.ValidateCommand(req); err != nil {
		t.Fatalf("ValidateCommand(%+v) returned error: %v", req, err)
	}
}

func assertInvalidCommand(t *testing.T, req validation.CommandRequest, wantErr error) {
	t.Helper()

	err := validation.ValidateCommand(req)
	if !errors.Is(err, wantErr) {
		t.Fatalf("ValidateCommand(%+v) = %v, want %v", req, err, wantErr)
	}
}

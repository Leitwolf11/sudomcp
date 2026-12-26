// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package validation_test

import (
	"testing"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

func FuzzValidateCommand(f *testing.F) {
	f.Add("pacman", "-S", "firefox")
	f.Add("/usr/bin/id", "", "")
	f.Add("sh;id", "bad\x00", "")

	f.Fuzz(func(t *testing.T, cmd, arg1, arg2 string) {
		req := validation.CommandRequest{Command: cmd, Args: []string{arg1, arg2}}
		err := validation.ValidateCommand(req)

		if cmd == "" && err == nil {
			t.Fatal("expected error for empty command")
		}
	})
}

func FuzzValidateEnvName(f *testing.F) {
	f.Add("SUDO_PASSWORD")
	f.Add("1INVALID")
	f.Add("")

	f.Fuzz(func(t *testing.T, name string) {
		err := validation.ValidateEnvName(name)
		if name == "" && err == nil {
			t.Fatal("expected error for empty environment name")
		}
	})
}

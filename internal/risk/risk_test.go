// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package risk_test

import (
	"testing"

	"github.com/leitwolf11/sudomcp/internal/risk"
)

func TestWarnings(t *testing.T) {
	t.Parallel()

	risky := [][]string{
		{"/usr/bin/bash"},
		{"python3.14", "-c", "x"},
		{"env", "bash"},
		{"systemd-run", "id"},
		{"mkfs.ext4", "/dev/sda1"},
		{"RM", "-rf", "/x"},
		{"find", "/", "-exec", "sh", ";"},
		{"chmod", "777", "/etc"},
		{"reboot"},
	}
	for _, line := range risky {
		if len(risk.Warnings(line[0], line[1:])) == 0 {
			t.Errorf("no warning for %v", line)
		}
	}

	plain := [][]string{
		{"pacman", "-S", "bash"}, {"systemctl", "status", "sshd"}, {"find", "/", "-name", "x"},
	}
	for _, line := range plain {
		if found := risk.Warnings(line[0], line[1:]); len(found) != 0 {
			t.Errorf("warnings for %v: %v", line, found)
		}
	}
}

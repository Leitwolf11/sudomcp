// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package risk points out commands that deserve a second look before they are approved.
package risk

import (
	"path/filepath"
	"slices"
	"strings"
)

type class struct {
	warning  string
	programs []string
}

// Warnings returns what stands out about a command. It informs the user and blocks nothing; a
// command without a warning is not safe for that reason.
func Warnings(command string, args []string) []string {
	base := strings.ToLower(filepath.Base(command))
	program := strings.TrimRight(base, "0123456789.")

	var found []string

	for _, group := range classes() {
		if slices.Contains(group.programs, program) {
			found = append(found, group.warning)
		}
	}

	return append(found, specialWarnings(program, args)...)
}

func specialWarnings(program string, args []string) []string {
	if strings.HasPrefix(program, "mkfs") {
		return []string{destroysData}
	}

	if program == "find" && slices.ContainsFunc(args, isFindAction) {
		return []string{actsOnFinds}
	}

	return nil
}

func isFindAction(arg string) bool {
	return slices.Contains([]string{"-delete", "-exec", "-execdir", "-ok", "-okdir"}, arg)
}

const (
	destroysData   = "This command can destroy data for good."
	startsPrograms = "This command starts other programs as root."
	actsOnFinds    = "This command deletes what it finds or runs programs on it, as root."
	opensShell     = "This command runs a shell or an interpreter. It can do anything as root."
	changesAccess  = "This command changes who may do what on this system."
	stopsSystem    = "This command can stop the system or change how it starts."
)

func classes() []class {
	return []class{
		{warning: opensShell, programs: []string{
			"ash", "awk", "bash", "busybox", "csh", "dash", "fish", "gawk", "ksh", "lua", "mksh",
			"node", "nu", "perl", "php", "pwsh", "python", "ruby", "sh", "tcsh", "zsh",
		}},
		{warning: startsPrograms, programs: []string{
			"chroot", "doas", "env", "flock", "gdb", "nice", "nohup", "nsenter", "pkexec", "run0",
			"screen", "script", "setsid", "strace", "su", "sudo", "systemd-run", "timeout", "tmux",
			"unshare", "watch", "xargs",
		}},
		{warning: destroysData, programs: []string{
			"blkdiscard", "cfdisk", "cryptsetup", "dd", "fdisk", "gdisk", "mkswap", "parted", "rm",
			"sfdisk", "sgdisk", "shred", "truncate", "wipefs",
		}},
		{warning: changesAccess, programs: []string{
			"chgrp", "chmod", "chown", "chpasswd", "gpasswd", "groupadd", "passwd", "setcap",
			"setfacl", "useradd", "userdel", "usermod", "visudo",
		}},
		{warning: stopsSystem, programs: []string{
			"bootctl", "efibootmgr", "grub-install", "grub-mkconfig", "halt", "poweroff", "reboot",
			"shutdown",
		}},
	}
}

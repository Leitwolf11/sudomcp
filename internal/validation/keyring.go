// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package validation

import (
	"fmt"
	"strings"
)

// ValidateKeyringName validates the name under which a password is kept in the keyring.
func ValidateKeyringName(name string) error {
	if name == "" || len(name) > MaxKeyringNameBytes {
		return fmt.Errorf("%w: must have 1 to %d bytes", ErrInvalidKeyringName, MaxKeyringNameBytes)
	}

	if strings.ContainsFunc(name, isDisallowedKeyringChar) {
		return fmt.Errorf(
			"%w: only letters, digits, '.', '_' and '-' are allowed", ErrInvalidKeyringName,
		)
	}

	return nil
}

func isDisallowedKeyringChar(char rune) bool {
	const allowed = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789._-"

	return !strings.ContainsRune(allowed, char)
}

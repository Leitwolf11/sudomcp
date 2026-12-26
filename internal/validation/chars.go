// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package validation

import (
	"fmt"
	"strings"
)

const disallowedCommandChars = " \t\r\n;|&$`><\"'\\*?[]{}()!#~"

func checkPathBasics(path string) error {
	if path == "" {
		return fmt.Errorf("%w: must not be empty", ErrInvalidPath)
	}

	if len(path) > MaxCommandBytes {
		return fmt.Errorf("%w: exceeds %d bytes", ErrInvalidPath, MaxCommandBytes)
	}

	return checkPathControlChars(path)
}

func checkPathControlChars(path string) error {
	if hasControlChar(path) {
		return fmt.Errorf("%w: contains control character", ErrInvalidPath)
	}

	return nil
}

func hasDisallowedCommandChar(command string) bool {
	for i := range len(command) {
		if isDisallowedCommandByte(command[i]) {
			return true
		}
	}

	return false
}

func isDisallowedCommandByte(ch byte) bool {
	return isControlByte(ch) || strings.IndexByte(disallowedCommandChars, ch) >= 0
}

func hasControlChar(value string) bool {
	for i := range len(value) {
		if isControlByte(value[i]) {
			return true
		}
	}

	return false
}

func isControlByte(ch byte) bool {
	return ch < asciiSpace || ch == asciiDel
}

func validateEnvTail(tail string) error {
	for i := range len(tail) {
		if !isEnvBodyByte(tail[i]) {
			return fmt.Errorf("%w: contains invalid character", ErrInvalidEnvName)
		}
	}

	return nil
}

func isEnvStartByte(ch byte) bool {
	return isASCIIUpper(ch) || isASCIILower(ch) || ch == '_'
}

func isEnvBodyByte(ch byte) bool {
	return isEnvStartByte(ch) || isASCIIDigit(ch)
}

func isASCIIUpper(ch byte) bool {
	return ch >= 'A' && ch <= 'Z'
}

func isASCIILower(ch byte) bool {
	return ch >= 'a' && ch <= 'z'
}

func isASCIIDigit(ch byte) bool {
	return ch >= '0' && ch <= '9'
}

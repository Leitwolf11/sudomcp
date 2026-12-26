// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package logging configures structured stderr logging with automatic redaction.
package logging

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"strings"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrInvalidLogLevel indicates an unsupported log level name.
	ErrInvalidLogLevel sentinelError = "invalid log level"

	redactedValue  = "[REDACTED]"
	maxLogValueLen = 256
	maxErrLen      = 256
	opIDByteLen    = 16
	asciiSpace     = 0x20
	asciiDel       = 0x7f
)

// New creates a structured JSON logger that writes exclusively to writer.
func New(writer io.Writer, level slog.Level) *slog.Logger {
	if writer == nil {
		writer = io.Discard
	}

	opts := &slog.HandlerOptions{
		Level:       level,
		ReplaceAttr: sanitizeAttr,
	}

	return slog.New(slog.NewJSONHandler(writer, opts))
}

// ParseLevel parses DEBUG, INFO, WARN, or ERROR case-insensitively.
func ParseLevel(raw string) (slog.Level, error) {
	levels := map[string]slog.Level{
		"":      slog.LevelInfo,
		"DEBUG": slog.LevelDebug,
		"INFO":  slog.LevelInfo,
		"WARN":  slog.LevelWarn,
		"ERROR": slog.LevelError,
	}

	normalized := strings.ToUpper(strings.TrimSpace(raw))
	if level, ok := levels[normalized]; ok {
		return level, nil
	}

	return slog.LevelInfo, fmt.Errorf(
		"%w: must be DEBUG, INFO, WARN, or ERROR",
		ErrInvalidLogLevel,
	)
}

// NewOperationID generates a random hexadecimal operation identifier.
func NewOperationID() string {
	buf := make([]byte, opIDByteLen)
	if _, err := rand.Read(buf); err != nil {
		return "00000000000000000000000000000000"
	}

	return hex.EncodeToString(buf)
}

// SanitizeError returns a bounded, control-character-free error summary.
func SanitizeError(err error) string {
	if err == nil {
		return ""
	}

	return cleanBoundedString(err.Error(), maxErrLen)
}

func sanitizeAttr(_ []string, attr slog.Attr) slog.Attr {
	if isSensitiveKey(attr.Key) {
		return slog.String(attr.Key, redactedValue)
	}

	if attr.Value.Kind() == slog.KindString {
		cleaned := cleanBoundedString(attr.Value.String(), maxLogValueLen)

		return slog.String(attr.Key, cleaned)
	}

	return attr
}

func isSensitiveKey(key string) bool {
	return hasSensitiveKeyword(strings.ToLower(key))
}

func hasSensitiveKeyword(lower string) bool {
	keywords := [...]string{
		"password",
		"passwd",
		"secret",
		"token",
		"credential",
		"auth",
		"env",
	}

	for _, kw := range keywords {
		if strings.Contains(lower, kw) {
			return true
		}
	}

	return false
}

func cleanBoundedString(raw string, maxLen int) string {
	limit := min(len(raw), maxLen)
	out := make([]byte, limit)

	for i := range limit {
		out[i] = sanitizeByte(raw[i])
	}

	return string(out)
}

func sanitizeByte(ch byte) byte {
	if ch < asciiSpace || ch == asciiDel {
		return ' '
	}

	return ch
}

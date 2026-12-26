// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package logging_test

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/logging"
)

const (
	errSample         = textError("sample\nerror\x00value")
	longSampleRepeat  = 400
	expectedOpIDBytes = 32
	expectedMaxLen    = 256
)

type textError string

func (e textError) Error() string {
	return string(e)
}

func TestParseLevelValid(t *testing.T) {
	t.Parallel()

	cases := []struct {
		raw  string
		want slog.Level
	}{
		{raw: "", want: slog.LevelInfo},
		{raw: "debug", want: slog.LevelDebug},
		{raw: " INFO ", want: slog.LevelInfo},
		{raw: "warn", want: slog.LevelWarn},
		{raw: "ERROR", want: slog.LevelError},
	}

	for _, tc := range cases {
		t.Run(tc.raw, func(t *testing.T) {
			t.Parallel()
			assertParsedLevel(t, tc.raw, tc.want)
		})
	}
}

func TestParseLevelInvalid(t *testing.T) {
	t.Parallel()

	_, err := logging.ParseLevel("TRACE")
	if !errors.Is(err, logging.ErrInvalidLogLevel) {
		t.Fatalf("expected ErrInvalidLogLevel, got %v", err)
	}
}

func TestLoggerRedactsAndBounds(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	logger := logging.New(&buf, slog.LevelDebug)
	logger.InfoContext(t.Context(), "audit",
		slog.String("password", "placeholder-secret"),
		slog.String("secret_token", "placeholder-token"),
		slog.String("env_var", "placeholder-env"),
		slog.String("detail", strings.Repeat("a", longSampleRepeat)),
	)

	assertRedactedOutput(t, buf.String())
}

func TestLoggerNilWriter(t *testing.T) {
	t.Parallel()

	logger := logging.New(nil, slog.LevelInfo)
	logger.InfoContext(t.Context(), "discarded")
}

func TestNewOperationID(t *testing.T) {
	t.Parallel()

	first := logging.NewOperationID()
	second := logging.NewOperationID()

	if len(first) != expectedOpIDBytes || first == second {
		t.Fatalf("unexpected operation IDs: %q, %q", first, second)
	}
}

func TestSanitizeError(t *testing.T) {
	t.Parallel()

	if got := logging.SanitizeError(nil); got != "" {
		t.Fatalf("expected empty string for nil error, got %q", got)
	}

	if cleaned := logging.SanitizeError(errSample); cleaned != "sample error value" {
		t.Fatalf("unexpected sanitized error: %q", cleaned)
	}

	longErr := textError(strings.Repeat("x", longSampleRepeat))
	if got := logging.SanitizeError(longErr); len(got) != expectedMaxLen {
		t.Fatalf("expected bounded length %d, got %d", expectedMaxLen, len(got))
	}
}

func assertParsedLevel(t *testing.T, raw string, want slog.Level) {
	t.Helper()

	got, err := logging.ParseLevel(raw)
	if err != nil {
		t.Fatalf("unexpected error for %q: %v", raw, err)
	}

	if got != want {
		t.Fatalf("ParseLevel(%q) = %v, want %v", raw, got, want)
	}
}

func assertRedactedOutput(t *testing.T, out string) {
	t.Helper()

	forbidden := []string{"placeholder-secret", "placeholder-token", "placeholder-env"}
	for _, secret := range forbidden {
		if strings.Contains(out, secret) {
			t.Fatalf("sensitive value %q leaked into log: %s", secret, out)
		}
	}

	if !strings.Contains(out, "[REDACTED]") {
		t.Fatalf("expected redaction marker in log: %s", out)
	}
}

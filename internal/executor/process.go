// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"time"
)

const (
	defaultWaitDelay = 5 * time.Second
	exitCodeFailed   = -1
	// messageLocale keeps the messages of sudo in English and output in UTF-8.
	messageLocale = "LC_ALL=C.UTF-8"
)

// ProcessSpec describes a single subprocess invocation.
type ProcessSpec struct {
	Stdin     io.Reader
	Stdout    io.Writer
	Stderr    io.Writer
	Path      string
	Args      []string
	Env       []string
	WaitDelay time.Duration
}

// ProcessResult holds the exit code and execution error of a process run.
type ProcessResult struct {
	Err      error
	ExitCode int
}

// Runner executes a single process specification.
type Runner interface {
	Run(ctx context.Context, spec *ProcessSpec) ProcessResult
}

// OSRunner executes real Linux processes via os/exec without shell evaluation.
type OSRunner struct{}

// Run executes spec using exec.CommandContext with safe cancellation and wait delay.
func (OSRunner) Run(ctx context.Context, spec *ProcessSpec) ProcessResult {
	//nolint:gosec // G204: spec.Path is validated sudo; args are policy-checked and approved.
	cmd := exec.CommandContext(ctx, spec.Path, spec.Args...)
	configureCmd(cmd, spec)

	err := cmd.Run()

	return ProcessResult{
		Err:      err,
		ExitCode: extractExitCode(err),
	}
}

func configureCmd(cmd *exec.Cmd, spec *ProcessSpec) {
	cmd.Env = spec.Env
	cmd.Stdin = spec.Stdin
	cmd.Stdout = spec.Stdout
	cmd.Stderr = spec.Stderr
	cmd.WaitDelay = resolveWaitDelay(spec.WaitDelay)
	cmd.Cancel = func() error {
		return cancelProcess(cmd)
	}
}

func resolveWaitDelay(delay time.Duration) time.Duration {
	if delay <= 0 {
		return defaultWaitDelay
	}

	return delay
}

func cancelProcess(cmd *exec.Cmd) error {
	if cmd.Process == nil {
		return nil
	}

	err := cmd.Process.Kill()
	if errors.Is(err, syscall.EPERM) || errors.Is(err, syscall.ESRCH) {
		return nil
	}

	if err != nil {
		return fmt.Errorf("%w: %w", ErrProcessFailed, err)
	}

	return nil
}

func extractExitCode(err error) int {
	if err == nil {
		return 0
	}

	if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
		return exitErr.ExitCode()
	}

	return exitCodeFailed
}

// SanitizedEnv builds a minimal environment excluding sensitive variables.
func SanitizedEnv(environ []string, excludedVar string) []string {
	result := make([]string, 0, len(environ)+1)

	for _, entry := range environ {
		if shouldKeepEnv(entry, excludedVar) {
			result = append(result, entry)
		}
	}

	return append(result, messageLocale)
}

func shouldKeepEnv(entry, excludedVar string) bool {
	key, _, found := strings.Cut(entry, "=")
	if !found || key == excludedVar {
		return false
	}

	return isAllowedEnvKey(key)
}

func isAllowedEnvKey(key string) bool {
	allowed := [...]string{
		"HOME",
		"LANG",
		"LOGNAME",
		"PATH",
		"TERM",
		"TZ",
		"USER",
	}

	return slices.Contains(allowed[:], key)
}

func makePasswordPayload(pwBytes []byte) []byte {
	payload := make([]byte, len(pwBytes)+1)
	copy(payload, pwBytes)
	payload[len(pwBytes)] = '\n'

	return payload
}

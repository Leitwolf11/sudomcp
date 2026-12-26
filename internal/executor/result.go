// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/leitwolf11/sudomcp/internal/authorization"
)

const (
	statusOK        = "succeeded"
	statusFailed    = "failed"
	statusTimedOut  = "timed_out"
	statusCanceled  = "canceled"
	noPassPrefixLen = 4
	passPrefixLen   = 6

	exitCodeSudoRefused = 1
)

// Result contains the structured outcome of a privileged command execution.
type Result struct {
	Stdout     string `json:"stdout"`
	Stderr     string `json:"stderr"`
	Status     string `json:"status"`
	ExitCode   int    `json:"exit_code"`
	DurationMS int64  `json:"duration_ms"`
	TimedOut   bool   `json:"timed_out"`
	Canceled   bool   `json:"canceled"`
	Truncated  bool   `json:"truncated"`
	// StillRunning says that the command goes on after this result.
	StillRunning bool `json:"still_running"`
}

type outputCapture struct {
	stdout *limitedBuffer
	stderr *limitedBuffer
}

// job is one approved command with everything needed to run it.
type job struct {
	cmd      authorization.AuthorizedCommand
	capture  outputCapture
	sudoPath string
	env      []string
	payload  []byte
}

func newOutputCapture(maxBytes int) outputCapture {
	return outputCapture{
		stdout: newLimitedBuffer(maxBytes),
		stderr: newLimitedBuffer(maxBytes),
	}
}

func (c outputCapture) reset() {
	c.stdout.Reset()
	c.stderr.Reset()
}

func finishedResult(proc ProcessResult, capture outputCapture, elapsed time.Duration) Result {
	res := capturedResult(capture, elapsed)
	res.ExitCode = proc.ExitCode
	res.Status = statusOK

	if proc.Err != nil {
		res.Status = statusFailed
	}

	return res
}

func unfinishedResult(cause error, capture outputCapture, elapsed time.Duration) Result {
	res := capturedResult(capture, elapsed)
	res.ExitCode = exitCodeFailed
	res.StillRunning = true
	res.TimedOut = errors.Is(cause, context.DeadlineExceeded)
	res.Canceled = !res.TimedOut
	res.Status = statusCanceled

	if res.TimedOut {
		res.Status = statusTimedOut
	}

	return res
}

func capturedResult(capture outputCapture, elapsed time.Duration) Result {
	return Result{
		Stdout:     capture.stdout.String(),
		Stderr:     capture.stderr.String(),
		DurationMS: elapsed.Milliseconds(),
		Truncated:  capture.stdout.Truncated() || capture.stderr.Truncated(),
	}
}

func (j *job) spec(args []string, stdin io.Reader) *ProcessSpec {
	return &ProcessSpec{
		Path:   j.sudoPath,
		Args:   args,
		Env:    j.env,
		Stdin:  stdin,
		Stdout: j.capture.stdout,
		Stderr: j.capture.stderr,
	}
}

// passwordRequired reports whether sudo refused to start the command for want of a password. The
// whole output has to be that one message, which the locale set by SanitizedEnv keeps in English.
func passwordRequired(proc ProcessResult, capture outputCapture) bool {
	refusals := [...]string{
		"sudo: a password is required",                 // sudo
		"sudo: interactive authentication is required", // sudo-rs
	}

	return proc.ExitCode == exitCodeSudoRefused && capture.stdout.String() == "" &&
		slices.Contains(refusals[:], strings.TrimSpace(capture.stderr.String()))
}

func buildSudoNoPassArgs(cmd authorization.AuthorizedCommand) []string {
	cmdArgs := cmd.Args()
	args := make([]string, 0, len(cmdArgs)+noPassPrefixLen)
	args = append(args, "-k", "-n", "--", cmd.Command())

	return append(args, cmdArgs...)
}

func buildSudoPassArgs(cmd authorization.AuthorizedCommand) []string {
	cmdArgs := cmd.Args()
	args := make([]string, 0, len(cmdArgs)+passPrefixLen)
	args = append(args, "-k", "-S", "-p", "", "--", cmd.Command())

	return append(args, cmdArgs...)
}

func positiveOrDefault(value, fallback int) int {
	if value <= 0 {
		return fallback
	}

	return value
}

func durationOrDefault(value, fallback time.Duration) time.Duration {
	if value <= 0 {
		return fallback
	}

	return value
}

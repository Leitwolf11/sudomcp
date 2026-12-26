// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package executor runs authorized privileged commands through sudo with strict bounds.
package executor

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/config"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrInvalidConfig indicates missing or invalid executor parameters.
	ErrInvalidConfig sentinelError = "invalid executor input"
	// ErrProcessFailed indicates an unexpected subprocess failure.
	ErrProcessFailed sentinelError = "process execution failed"
	// ErrBusy indicates that no execution slot became free in time.
	ErrBusy sentinelError = "another privileged command is still running"

	// DefaultTimeout is how long a caller waits for a privileged command by default.
	DefaultTimeout = 30 * time.Minute
	// DefaultMaxOutputBytes bounds captured bytes per stream (stdout and stderr).
	DefaultMaxOutputBytes = 1024 * 1024
	// DefaultMaxConcurrency bounds simultaneously running privileged commands.
	DefaultMaxConcurrency = 1

	cleanupTimeout = 5 * time.Second
)

// Options configures Executor runtime bounds and dependencies.
type Options struct {
	Runner         Runner
	Environ        func() []string
	Timeout        time.Duration
	MaxOutputBytes int
	MaxConcurrency int
}

// Executor runs authorized commands with concurrency, timeout, and output bounds.
type Executor struct {
	runner         Runner
	environ        func() []string
	slots          chan struct{}
	timeout        time.Duration
	maxOutputBytes int
}

// New creates an Executor with safe defaults for unset options.
func New(opts Options) *Executor {
	runner := opts.Runner
	if runner == nil {
		runner = OSRunner{}
	}

	envFn := opts.Environ
	if envFn == nil {
		envFn = os.Environ
	}

	maxConc := positiveOrDefault(opts.MaxConcurrency, DefaultMaxConcurrency)

	return &Executor{
		runner:         runner,
		environ:        envFn,
		slots:          make(chan struct{}, maxConc),
		timeout:        durationOrDefault(opts.Timeout, DefaultTimeout),
		maxOutputBytes: positiveOrDefault(opts.MaxOutputBytes, DefaultMaxOutputBytes),
	}
}

// Execute runs an authorized command via sudo without leaking credentials to child stdin.
//
// A command that outlives the timeout or its caller is not interrupted: SudoMCP may not signal a
// process of root, and closing its output could break it halfway, for example during a system
// upgrade. The result then says that the command is still running.
func (e *Executor) Execute(
	ctx context.Context,
	cmd authorization.AuthorizedCommand,
	loaded config.Loaded,
) (Result, error) {
	if cmd.Command() == "" || loaded.SudoPath == "" {
		return Result{}, ErrInvalidConfig
	}

	timeout := durationOrDefault(loaded.Timeout, e.timeout)
	if err := e.acquireSlot(ctx, timeout); err != nil {
		return Result{}, err
	}

	return e.runWithinTimeout(ctx, e.newJob(cmd, loaded), timeout), nil
}

func (e *Executor) newJob(cmd authorization.AuthorizedCommand, loaded config.Loaded) *job {
	password := loaded.Password.Bytes()
	defer config.ZeroBytes(password)

	return &job{
		cmd:      cmd,
		sudoPath: loaded.SudoPath,
		env:      SanitizedEnv(e.environ(), loaded.SensitiveEnvName),
		payload:  makePasswordPayload(password),
		capture:  newOutputCapture(e.maxOutputBytes),
	}
}

func (e *Executor) acquireSlot(ctx context.Context, timeout time.Duration) error {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	select {
	case e.slots <- struct{}{}:
		return nil
	case <-waitCtx.Done():
		return fmt.Errorf("%w: %w", ErrBusy, waitCtx.Err())
	}
}

func (e *Executor) releaseSlot() {
	<-e.slots
}

func (e *Executor) runWithinTimeout(ctx context.Context, work *job, timeout time.Duration) Result {
	waitCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	done := make(chan ProcessResult, 1)
	start := time.Now()

	go e.runToEnd(context.WithoutCancel(ctx), work, done)

	select {
	case proc := <-done:
		return finishedResult(proc, work.capture, time.Since(start))
	case <-waitCtx.Done():
		return unfinishedResult(waitCtx.Err(), work.capture, time.Since(start))
	}
}

func (e *Executor) runToEnd(ctx context.Context, work *job, done chan<- ProcessResult) {
	proc := e.runJob(ctx, work)

	config.ZeroBytes(work.payload)
	e.invalidateTimestamp(ctx, work)
	e.releaseSlot()

	done <- proc
}

// runJob lets sudo itself decide whether the command needs a password. Without one, sudo refuses
// before it starts the command. The password is written only after such a refusal, so it never
// reaches the standard input of a command that NOPASSWD applies to.
func (e *Executor) runJob(ctx context.Context, work *job) ProcessResult {
	proc := e.runner.Run(ctx, work.spec(buildSudoNoPassArgs(work.cmd), nil))
	if !passwordRequired(proc, work.capture) {
		return proc
	}

	work.capture.reset()

	return e.runner.Run(ctx, work.spec(
		buildSudoPassArgs(work.cmd),
		bytes.NewReader(work.payload),
	))
}

func (e *Executor) invalidateTimestamp(ctx context.Context, work *job) {
	cleanupCtx, cancel := context.WithTimeout(ctx, cleanupTimeout)
	defer cancel()

	_ = e.runner.Run(cleanupCtx, &ProcessSpec{
		Path: work.sudoPath, Args: []string{"-k"}, Env: work.env,
		Stdout: io.Discard, Stderr: io.Discard,
	})
}

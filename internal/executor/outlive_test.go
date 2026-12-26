// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor_test

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/leitwolf11/sudomcp/internal/executor"
)

const settleTime = 5 * time.Second

// A command that takes longer than the timeout must end undisturbed.
func TestCommandOutlivesTimeoutAndCancellation(t *testing.T) {
	t.Parallel()

	cases := map[string]func(context.Context) (context.Context, context.CancelFunc){
		"timed_out": context.WithCancel,
		"canceled": func(ctx context.Context) (context.Context, context.CancelFunc) {
			canceled, cancel := context.WithCancel(ctx)
			time.AfterFunc(shortTimeout, cancel)

			return canceled, cancel
		},
	}

	for name, prepare := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			ctx, cancel := prepare(t.Context())
			defer cancel()

			assertOutlives(ctx, t, name)
		})
	}
}

func assertOutlives(ctx context.Context, t *testing.T, status string) {
	t.Helper()

	release := make(chan struct{})
	ended := make(chan error, 1)
	timeout := settleTime

	if status == "timed_out" {
		timeout = shortTimeout
	}

	exec := newTestExecutor(&fakeRunner{handler: slowHandler(release, ended)}, timeout, smallCap)

	res, err := exec.Execute(ctx, mustAuthorizeUname(t), sampleLoaded())
	if err != nil || res.Status != status || !res.StillRunning || res.Stdout != "started" {
		t.Fatalf("result = %+v, err = %v", res, err)
	}

	close(release)

	select {
	case ctxErr := <-ended:
		if ctxErr != nil {
			t.Fatalf("the command was interrupted: %v", ctxErr)
		}
	case <-time.After(settleTime):
		t.Fatal("the command did not end")
	}
}

func slowHandler(
	release <-chan struct{},
	ended chan<- error,
) func(context.Context, *executor.ProcessSpec) executor.ProcessResult {
	return func(ctx context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
		if !slices.Contains(spec.Args, "--") {
			return executor.ProcessResult{}
		}

		writeText(spec.Stdout, "started")

		<-release

		ended <- ctx.Err()

		return executor.ProcessResult{}
	}
}

// Only sudo's own refusal may lead to a second run: a command that failed must not run twice.
func TestFailedCommandRunsOnce(t *testing.T) {
	t.Parallel()

	for _, stderr := range []string{
		"", "error: target not found\n", "note\nsudo: a password is required\n",
	} {
		var runs atomic.Int32

		runner := &fakeRunner{
			handler: func(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
				if slices.Contains(spec.Args, "--") {
					runs.Add(1)
				}

				writeText(spec.Stderr, stderr)

				return executor.ProcessResult{Err: errCmdFailed, ExitCode: 1}
			},
		}
		exec := newTestExecutor(runner, time.Second, executor.DefaultMaxOutputBytes)

		res, err := exec.Execute(t.Context(), mustAuthorizeUname(t), sampleLoaded())
		if err != nil || res.Status != "failed" || runs.Load() != 1 {
			t.Fatalf("stderr %q: result %+v, err %v, runs %d", stderr, res, err, runs.Load())
		}
	}
}

func TestSudoRsRefusalAsksForPassword(t *testing.T) {
	t.Parallel()

	runner := &fakeRunner{
		handler: func(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
			if slices.Contains(spec.Args, "-n") {
				writeText(spec.Stderr, "sudo: interactive authentication is required\n")

				return executor.ProcessResult{Err: errCmdFailed, ExitCode: 1}
			}

			return executor.ProcessResult{}
		},
	}
	exec := newTestExecutor(runner, time.Second, executor.DefaultMaxOutputBytes)

	res, err := exec.Execute(t.Context(), mustAuthorizeUname(t), sampleLoaded())
	if err != nil || res.Status != statusSucceeded || res.Stderr != "" {
		t.Fatalf("result = %+v, err = %v", res, err)
	}
}

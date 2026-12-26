// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/validation"
)

func blockingRunner(started, release chan struct{}) *fakeRunner {
	return &fakeRunner{
		handler: func(ctx context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
			if !slices.Contains(spec.Args, "--") {
				return executor.ProcessResult{}
			}

			close(started)

			return waitRelease(ctx, release)
		},
	}
}

func waitRelease(ctx context.Context, release <-chan struct{}) executor.ProcessResult {
	select {
	case <-release:
		return executor.ProcessResult{}
	case <-ctx.Done():
		return executor.ProcessResult{Err: ctx.Err(), ExitCode: -1}
	}
}

func launchAsyncExec(t *testing.T, exec *executor.Executor) <-chan error {
	t.Helper()

	done := make(chan error, 1)
	cmd := mustAuthorizeUname(t)

	go func() {
		_, err := exec.Execute(t.Context(), cmd, sampleLoaded())
		done <- err
	}()

	return done
}

func newTestExecutor(runner executor.Runner, timeout time.Duration, maxOut int) *executor.Executor {
	return executor.New(executor.Options{
		Runner:         runner,
		Environ:        sampleEnviron,
		Timeout:        timeout,
		MaxOutputBytes: maxOut,
		MaxConcurrency: 1,
	})
}

func sampleEnviron() []string {
	return []string{"PATH=/usr/bin", "TEST_SECRET=placeholder"}
}

func mustAuthorizeUname(t *testing.T, args ...string) authorization.AuthorizedCommand {
	t.Helper()

	req := validation.CommandRequest{Command: testUnameCmd, Args: args}
	proof := authorization.ApprovalProof{
		Approved:    true,
		Fingerprint: authorization.Fingerprint(req),
	}

	auth, err := authorization.NewPolicy().Authorize(req, proof)
	if err != nil {
		t.Fatalf("authorize failed: %v", err)
	}

	return auth
}

func sampleLoaded() config.Loaded {
	return config.Loaded{
		SudoPath:         "/usr/bin/sudo",
		SensitiveEnvName: "TEST_SECRET",
		Password:         config.NewSecret([]byte("placeholder-pw")),
	}
}

func assertSuccessResult(t *testing.T, res executor.Result, runner *fakeRunner) {
	t.Helper()

	if res.Status != statusSucceeded || res.Stdout != "ok-out" || res.Stderr != "ok-err" {
		t.Fatalf("unexpected execution result: %+v", res)
	}

	assertSudoCallSequence(t, res.ExitCode, runner.calls)
}

func assertSudoCallSequence(t *testing.T, exitCode int, calls []recordedCall) {
	t.Helper()

	if exitCode != 0 || len(calls) != expectedSudoStep {
		t.Fatalf("unexpected exit=%d calls=%d", exitCode, len(calls))
	}

	if calls[1].stdin != "placeholder-pw\n" || calls[2].args[0] != "-k" {
		t.Fatalf("unexpected sudo call sequence: %+v", calls)
	}
}

func assertTruncatedFailure(t *testing.T, res executor.Result) {
	t.Helper()

	if !res.Truncated || res.Stdout != strings.Repeat("0123456789abcdef", 4) {
		t.Fatalf("unexpected truncated stdout: %+v", res)
	}

	if res.Status != "failed" || res.ExitCode != 2 {
		t.Fatalf("unexpected failure status: %+v", res)
	}
}

func assertExecuteErr(
	t *testing.T,
	exec *executor.Executor,
	cmd authorization.AuthorizedCommand,
	wantErr error,
) {
	t.Helper()

	if _, err := exec.Execute(t.Context(), cmd, sampleLoaded()); !errors.Is(err, wantErr) {
		t.Fatalf("Execute error = %v, want %v", err, wantErr)
	}
}

func refuseWithoutPassword(spec *executor.ProcessSpec) executor.ProcessResult {
	writeText(spec.Stderr, "sudo: a password is required\n")

	return executor.ProcessResult{Err: errCmdFailed, ExitCode: 1}
}

func passwordSuccessHandler(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	if slices.Contains(spec.Args, "-n") {
		return refuseWithoutPassword(spec)
	}

	if slices.Contains(spec.Args, "--") {
		writeText(spec.Stdout, "ok-out")
		writeText(spec.Stderr, "ok-err")
	}

	return executor.ProcessResult{ExitCode: 0}
}

func passwordlessSuccessHandler(
	_ context.Context,
	spec *executor.ProcessSpec,
) executor.ProcessResult {
	if slices.Contains(spec.Args, "--") {
		writeText(spec.Stdout, "ok-out")
	}

	return executor.ProcessResult{ExitCode: 0}
}

func truncatedFailureHandler(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	if slices.Contains(spec.Args, "-n") {
		return refuseWithoutPassword(spec)
	}

	if slices.Contains(spec.Args, "--") {
		writeText(spec.Stdout, strings.Repeat("0123456789abcdef", 5))

		return executor.ProcessResult{Err: errCmdFailed, ExitCode: 2}
	}

	return executor.ProcessResult{}
}

func failingRunnerHandler(_ context.Context, _ *executor.ProcessSpec) executor.ProcessResult {
	return executor.ProcessResult{Err: errCmdFailed, ExitCode: 1}
}

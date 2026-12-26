// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor_test

import (
	"context"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/executor"
)

const (
	errCmdFailed     = testError("command exited non-zero")
	smallCap         = 64
	expectedSudoStep = 3
	testUnameCmd     = "uname"
	statusSucceeded  = "succeeded"
)

type testError string

func (e testError) Error() string {
	return string(e)
}

type recordedCall struct {
	path  string
	stdin string
	args  []string
	env   []string
}

type fakeRunner struct {
	handler func(context.Context, *executor.ProcessSpec) executor.ProcessResult
	calls   []recordedCall
	mu      sync.Mutex
}

func (f *fakeRunner) Run(ctx context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	stdinStr := readStdinString(spec.Stdin)

	f.mu.Lock()
	f.calls = append(f.calls, recordedCall{
		path:  spec.Path,
		stdin: stdinStr,
		args:  slices.Clone(spec.Args),
		env:   slices.Clone(spec.Env),
	})
	f.mu.Unlock()

	return f.handler(ctx, spec)
}

func TestExecuteWithPasswordAndCleanup(t *testing.T) {
	t.Parallel()

	runner := &fakeRunner{handler: passwordSuccessHandler}
	exec := newTestExecutor(runner, time.Second, executor.DefaultMaxOutputBytes)

	res, err := exec.Execute(t.Context(), mustAuthorizeUname(t, "-a"), sampleLoaded())
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}

	assertSuccessResult(t, res, runner)
}

func TestExecutePasswordlessDoesNotSendPassword(t *testing.T) {
	t.Parallel()

	runner := &fakeRunner{handler: passwordlessSuccessHandler}
	exec := newTestExecutor(runner, time.Second, executor.DefaultMaxOutputBytes)

	res, err := exec.Execute(t.Context(), mustAuthorizeUname(t), sampleLoaded())
	if err != nil {
		t.Fatalf("unexpected execute error: %v", err)
	}

	if res.Status != statusSucceeded || runner.calls[0].stdin != "" || len(runner.calls) != 2 {
		t.Fatalf("expected empty stdin for NOPASSWD run: res=%+v calls=%+v", res, runner.calls)
	}
}

func TestExecuteOutputTruncationAndFailure(t *testing.T) {
	t.Parallel()

	runner := &fakeRunner{handler: truncatedFailureHandler}
	exec := newTestExecutor(runner, time.Second, smallCap)

	res, err := exec.Execute(t.Context(), mustAuthorizeUname(t), sampleLoaded())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	assertTruncatedFailure(t, res)
}

func TestExecuteInvalidInput(t *testing.T) {
	t.Parallel()

	runner := &fakeRunner{handler: failingRunnerHandler}
	exec := newTestExecutor(runner, time.Second, executor.DefaultMaxOutputBytes)

	assertExecuteErr(t, exec, authorization.AuthorizedCommand{}, executor.ErrInvalidConfig)
}

func TestExecuteConcurrencyBusy(t *testing.T) {
	t.Parallel()

	started := make(chan struct{})
	release := make(chan struct{})
	exec := newTestExecutor(
		blockingRunner(started, release),
		time.Second,
		executor.DefaultMaxOutputBytes,
	)
	done := launchAsyncExec(t, exec)

	<-started
	assertBusyOnCancel(t, exec)
	close(release)

	if firstErr := <-done; firstErr != nil {
		t.Fatalf("first execution failed: %v", firstErr)
	}
}

func TestSanitizedEnvAndOSRunner(t *testing.T) {
	t.Parallel()

	env := executor.SanitizedEnv(
		[]string{"PATH=/usr/bin", "SUDO_PASSWORD=secret", "LD_PRELOAD=/bad.so", "HOME=/home/a"},
		"SUDO_PASSWORD",
	)
	joined := strings.Join(env, ",")

	if strings.Contains(joined, "SUDO_PASSWORD") || strings.Contains(joined, "LD_PRELOAD") {
		t.Fatalf("sensitive variable leaked into env: %v", env)
	}

	proc := executor.OSRunner{}.Run(t.Context(), &executor.ProcessSpec{Path: "/usr/bin/true"})
	if proc.Err != nil || proc.ExitCode != 0 {
		t.Fatalf("OSRunner true failed: %+v", proc)
	}
}

func assertBusyOnCancel(t *testing.T, exec *executor.Executor) {
	t.Helper()

	cancelCtx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := exec.Execute(cancelCtx, mustAuthorizeUname(t), sampleLoaded())
	if !errors.Is(err, executor.ErrBusy) {
		t.Fatalf("expected ErrBusy, got %v", err)
	}
}

func readStdinString(reader io.Reader) string {
	if reader == nil {
		return ""
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return ""
	}

	return string(data)
}

func writeText(writer io.Writer, text string) {
	if _, err := io.WriteString(writer, text); err != nil {
		return
	}
}

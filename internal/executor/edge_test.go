// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor_test

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/leitwolf11/sudomcp/internal/executor"
)

const (
	shortTimeout = 25 * time.Millisecond
	customDelay  = 50 * time.Millisecond
)

func TestNewDefaultsAndOSRunnerFailureAndCancel(t *testing.T) {
	t.Parallel()

	if executor.New(executor.Options{}) == nil {
		t.Fatal("expected non-nil default executor")
	}

	assertOSRunnerExit(t, &executor.ProcessSpec{Path: "/usr/bin/false", WaitDelay: customDelay}, 1)
	assertOSRunnerExit(t, &executor.ProcessSpec{Path: "/nonexistent/sudomcp-binary"}, -1)

	cancelCtx, cancel := context.WithTimeout(t.Context(), shortTimeout)
	defer cancel()

	sleepProc := executor.OSRunner{}.Run(cancelCtx, &executor.ProcessSpec{
		Path: "/usr/bin/sleep",
		Args: []string{"5"},
	})
	if sleepProc.Err == nil {
		t.Fatal("expected canceled sleep process error")
	}
}

func TestExecuteMultipleWrites(t *testing.T) {
	t.Parallel()

	assertRepeatedTruncatedWrites(t)
}

func assertOSRunnerExit(t *testing.T, spec *executor.ProcessSpec, wantCode int) {
	t.Helper()

	proc := executor.OSRunner{}.Run(t.Context(), spec)
	if proc.Err == nil || proc.ExitCode != wantCode {
		t.Fatalf("got %+v, want error with exit code %d", proc, wantCode)
	}
}

func assertRepeatedTruncatedWrites(t *testing.T) {
	t.Helper()

	runner := &fakeRunner{handler: multiWriteHandler}
	exec := newTestExecutor(runner, time.Second, smallCap)

	res, err := exec.Execute(t.Context(), mustAuthorizeUname(t), sampleLoaded())
	if err != nil || !res.Truncated || res.Stdout != strings.Repeat("1", smallCap) {
		t.Fatalf("expected truncated output after second write, got %+v err=%v", res, err)
	}
}

func multiWriteHandler(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	if slices.Contains(spec.Args, "-n") {
		return refuseWithoutPassword(spec)
	}

	if slices.Contains(spec.Args, "--") {
		writeText(spec.Stdout, strings.Repeat("1", smallCap))
		writeText(spec.Stdout, "extra")
		writeText(spec.Stderr, "err")
	}

	return executor.ProcessResult{}
}

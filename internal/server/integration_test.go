// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server_test

import (
	"errors"
	"sync/atomic"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/server"
)

const (
	testUserUID   = 1000
	argKeyCommand = "command"
	toolExecName  = "sudo_exec"
	toolInfoName  = "sudo_info"
	cmdUname      = "uname"
	actionAccept  = "accept"
)

func TestNewRejectsRootExecution(t *testing.T) {
	t.Parallel()

	sys := fakeSystem(nil)
	sys.GetEUID = func() int { return 0 }

	_, err := server.New(&server.Options{System: sys})
	if !errors.Is(err, server.ErrRootExecutionForbidden) {
		t.Fatalf("expected ErrRootExecutionForbidden, got %v", err)
	}
}

func TestSudoInfoAndApprovedSudoExec(t *testing.T) {
	t.Parallel()

	var (
		logBuf    syncBuffer
		openCount atomic.Int32
	)

	session := connectTestClient(t, &logBuf, &openCount, approveHandler(true))
	infoRes := callTool(t, session, toolInfoName, map[string]any{})
	assertInfoResult(t, infoRes, true)

	execRes := callTool(t, session, toolExecName, map[string]any{
		argKeyCommand: cmdUname,
		"args":        []string{"-r"},
	})
	assertExecSuccess(t, execRes, logBuf.String())
}

func TestSudoExecDeniedNeverLoadsCredentials(t *testing.T) {
	t.Parallel()

	var (
		logBuf    syncBuffer
		openCount atomic.Int32
	)

	session := connectTestClient(t, &logBuf, &openCount, approveHandler(false))

	res := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})
	if !res.IsError {
		t.Fatalf("expected tool error on declined approval, got %+v", res)
	}

	if openCount.Load() != 0 {
		t.Fatalf("credentials must not be read when declined; reads=%d", openCount.Load())
	}
}

func TestSudoExecUnsupportedElicitationAndMalformedCommand(t *testing.T) {
	t.Parallel()

	var (
		logBuf    syncBuffer
		openCount atomic.Int32
	)

	session := connectTestClient(t, &logBuf, &openCount, nil)
	infoRes := callTool(t, session, toolInfoName, map[string]any{})
	assertInfoResult(t, infoRes, false)

	res := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})
	if !res.IsError {
		t.Fatal("expected rejection when client lacks elicitation support")
	}

	malformed := callTool(t, session, toolExecName, map[string]any{argKeyCommand: "../bash"})
	if !malformed.IsError || openCount.Load() != 1 {
		t.Fatalf("expected a rejection: %+v reads=%d", malformed, openCount.Load())
	}
}

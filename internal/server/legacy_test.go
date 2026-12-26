// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server_test

import (
	"context"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/server"
)

const legacyProtocolVersion = "2025-11-25"

func TestLegacyProtocolDirectElicitationApproved(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	srv := mustNewLegacyServer(t, &logBuf)
	session := wireClient(t, srv, &mcp.ClientOptions{ElicitationHandler: approveHandler(true)})
	res := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})

	assertExecSuccess(t, res, logBuf.String())
}

func TestLegacyProtocolDirectElicitationRejected(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	declinedSrv := mustNewLegacyServer(t, &logBuf)
	assertExecError(
		t,
		wireClient(t, declinedSrv, &mcp.ClientOptions{ElicitationHandler: approveHandler(false)}),
	)

	errSrv := mustNewLegacyServer(t, &logBuf)
	assertExecError(
		t,
		wireClient(t, errSrv, &mcp.ClientOptions{ElicitationHandler: failingElicitHandler}),
	)
}

func TestMultiRoundTripMissingApprovalKeyRejected(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	srv := mustNewTestServer(t, &logBuf, fakeSystem(nil), fakeExecHandler)
	session := wireManualMRTClient(t, srv, &mcp.ClientCapabilities{
		Elicitation: &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}},
	})

	first := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})
	assertWrongKeyRejected(t, session, first.RequestState)
}

func assertWrongKeyRejected(t *testing.T, session *mcp.ClientSession, state string) {
	t.Helper()

	params := &mcp.CallToolParams{
		Name:           toolExecName,
		Arguments:      map[string]any{argKeyCommand: cmdUname},
		InputResponses: mcp.InputResponseMap{"wrong_key": &mcp.ElicitResult{Action: actionAccept}},
		RequestState:   state,
	}

	res, err := session.CallTool(t.Context(), params)
	if err != nil || !res.IsError {
		t.Fatalf("expected error for missing approval key, got res=%+v err=%v", res, err)
	}
}

func failingElicitHandler(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	return nil, errFakeRun
}

func mustNewLegacyServer(t *testing.T, logBuf io.Writer) *server.Server {
	t.Helper()

	srv, err := server.New(&server.Options{
		Logger:                    logging.New(logBuf, slog.LevelDebug),
		System:                    fakeSystem(nil),
		Approver:                  approval.NewApprover(time.Second),
		SupportedProtocolVersions: []string{legacyProtocolVersion},
		Executor: executor.New(
			executor.Options{Runner: runnerFunc(fakeExecHandler)},
		),
	})
	if err != nil {
		t.Fatalf("server.New failed: %v", err)
	}

	return srv
}

func assertRejectedRetry(t *testing.T, session *mcp.ClientSession, cmd, state string) {
	t.Helper()

	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{
		Name:      toolExecName,
		Arguments: map[string]any{argKeyCommand: cmd},
		InputResponses: mcp.InputResponseMap{
			"approval": &mcp.ElicitResult{
				Action:  "accept",
				Content: map[string]any{"approved": true},
			},
		},
		RequestState: state,
	})
	if err != nil || !res.IsError {
		t.Fatalf("expected rejected retry for %q, got res=%+v err=%v", cmd, res, err)
	}
}

func assertExecError(t *testing.T, session *mcp.ClientSession) {
	t.Helper()

	res := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})
	if !res.IsError {
		t.Fatal("expected tool error")
	}
}

func assertExecSuccess(t *testing.T, res *mcp.CallToolResult, logs string) {
	t.Helper()

	if res.IsError {
		t.Fatalf("expected successful execution, got error; logs=%s", logs)
	}

	if strings.Contains(logs, "placeholder-secret") {
		t.Fatalf("credential leaked into server logs: %s", logs)
	}
}

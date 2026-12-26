// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/server"
	"github.com/leitwolf11/sudomcp/internal/version"
)

func connectTestClient(
	t *testing.T,
	logBuf io.Writer,
	openCount *atomic.Int32,
	elicitHandler func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error),
) *mcp.ClientSession {
	t.Helper()

	srv, err := server.New(&server.Options{
		Logger:   logging.New(logBuf, slog.LevelDebug),
		System:   fakeSystem(openCount),
		Approver: approval.NewApprover(time.Second),
		Version:  version.Info{Version: "v0.1.0", GOOS: "linux", GOARCH: "amd64"},
		Executor: executor.New(executor.Options{Runner: runnerFunc(fakeExecHandler)}),
	})
	if err != nil {
		t.Fatalf("server.New failed: %v", err)
	}

	return wireClient(t, srv, &mcp.ClientOptions{ElicitationHandler: elicitHandler})
}

func mustNewTestServer(
	t *testing.T,
	logBuf io.Writer,
	sys config.System,
	runFn func(context.Context, *executor.ProcessSpec) executor.ProcessResult,
) *server.Server {
	t.Helper()

	srv, err := server.New(&server.Options{
		Logger:   logging.New(logBuf, slog.LevelDebug),
		System:   sys,
		Approver: approval.NewApprover(time.Second),
		Executor: executor.New(executor.Options{Runner: runnerFunc(runFn)}),
	})
	if err != nil {
		t.Fatalf("server.New failed: %v", err)
	}

	return srv
}

func wireClient(t *testing.T, srv *server.Server, opts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()

	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)

	go startServer(ctx, srv, serverTransport)

	client := mcp.NewClient(&mcp.Implementation{Name: "test-client", Version: "1.0.0"}, opts)

	session, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client connect failed: %v", err)
	}

	t.Cleanup(func() { closeSession(session) })

	return session
}

func wireManualMRTClient(
	t *testing.T,
	srv *server.Server,
	caps *mcp.ClientCapabilities,
) *mcp.ClientSession {
	t.Helper()

	return wireClient(t, srv, &mcp.ClientOptions{
		Capabilities:   caps,
		MultiRoundTrip: &mcp.MultiRoundTripOptions{Disabled: true},
	})
}

func startServer(ctx context.Context, srv *server.Server, transport mcp.Transport) {
	if err := srv.Run(ctx, transport); err != nil {
		return
	}
}

func closeSession(session *mcp.ClientSession) {
	if err := session.Close(); err != nil {
		return
	}
}

func callTool(
	t *testing.T,
	session *mcp.ClientSession,
	name string,
	args map[string]any,
) *mcp.CallToolResult {
	t.Helper()

	res, err := session.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool(%s) failed: %v", name, err)
	}

	return res
}

func assertInfoResult(t *testing.T, res *mcp.CallToolResult, wantElicit bool) {
	t.Helper()

	out := decodeInfoOutput(t, res.StructuredContent)
	if out.ElicitationSupported != wantElicit || !out.ConfigValid || !out.SudoAvailable {
		t.Fatalf("unexpected info output: %+v", out)
	}
}

func decodeInfoOutput(t *testing.T, structured any) server.InfoOutput {
	t.Helper()

	data, err := json.Marshal(structured)
	if err != nil {
		t.Fatalf("marshal structured info failed: %v", err)
	}

	var out server.InfoOutput
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("unmarshal info failed: %v", err)
	}

	return out
}

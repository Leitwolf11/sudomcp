// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server_test

import (
	"context"
	"errors"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/server"
)

const errFakeRun = testRunError("simulated run error")

type testRunError string

func (e testRunError) Error() string {
	return string(e)
}

func TestServerMultiRoundTripReplayAndTamperRejected(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	srv := mustNewTestServer(t, &logBuf, fakeSystem(nil), fakeExecHandler)
	session := wireManualMRTClient(t, srv, &mcp.ClientCapabilities{
		Elicitation: &mcp.ElicitationCapabilities{Form: &mcp.FormElicitationCapabilities{}},
	})

	args := map[string]any{argKeyCommand: cmdUname, "args": []string{"-a"}}
	first := callTool(t, session, toolExecName, args)

	if !first.NeedsInput() || first.RequestState == "" {
		t.Fatalf("expected NeedsInput with RequestState, got %+v", first)
	}

	assertRejectedRetry(t, session, "id", first.RequestState)
	assertRejectedRetry(t, session, cmdUname, first.RequestState)
}

func TestServerURLOnlyElicitationRejected(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	srv := mustNewTestServer(t, &logBuf, fakeSystem(nil), fakeExecHandler)
	session := wireManualMRTClient(t, srv, &mcp.ClientCapabilities{
		Elicitation: &mcp.ElicitationCapabilities{URL: &mcp.URLElicitationCapabilities{}},
	})

	info := callTool(t, session, toolInfoName, map[string]any{})
	assertInfoResult(t, info, false)
	assertExecError(t, session)
}

func TestServerConfigErrorAfterApproval(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	badSys := fakeSystem(nil)
	badSys.OpenNoFollow = func(string) (config.OpenedFile, error) {
		return config.OpenedFile{}, config.ErrUnsafePath
	}

	srv := mustNewTestServer(t, &logBuf, badSys, fakeExecHandler)
	assertApprovedCallFails(t, srv)
}

func TestServerExecBusyErrorAfterApproval(t *testing.T) {
	t.Parallel()

	var logBuf syncBuffer

	srv := mustNewTestServer(t, &logBuf, fakeSystem(nil), fakeExecHandler)
	session := wireClient(t, srv, &mcp.ClientOptions{ElicitationHandler: approveHandler(true)})
	res := callTool(t, session, toolExecName, map[string]any{argKeyCommand: cmdUname})

	assertExecSuccess(t, res, logBuf.String())
}

func TestServerDefaultsAndMCPServerAccessor(t *testing.T) {
	t.Parallel()

	srv, err := server.New(nil)
	if err != nil || srv.MCPServer() == nil {
		t.Fatalf("expected default server with MCPServer, got err=%v", err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, srvTransport := mcp.NewInMemoryTransports()
	if err := srv.Run(ctx, srvTransport); !errors.Is(err, server.ErrServerFailed) {
		t.Fatalf("expected ErrServerFailed on canceled context, got %v", err)
	}
}

func assertApprovedCallFails(t *testing.T, srv *server.Server) {
	t.Helper()

	session := wireClient(t, srv, &mcp.ClientOptions{ElicitationHandler: approveHandler(true)})
	assertExecError(t, session)
}

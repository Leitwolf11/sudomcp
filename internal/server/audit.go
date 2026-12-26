// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/risk"
	"github.com/leitwolf11/sudomcp/internal/validation"
)

func usesMultiRoundTrip(req *mcp.CallToolRequest) bool {
	return req != nil && req.ProtocolVersion() >= multiRoundTripProtocol
}

func newApprovalRequest(opID string, cmdReq validation.CommandRequest) *approval.Request {
	return &approval.Request{
		OperationID: opID,
		Command:     cmdReq.Command,
		Args:        cmdReq.Args,
		Fingerprint: authorization.Fingerprint(cmdReq),
		Warnings:    risk.Warnings(cmdReq.Command, cmdReq.Args),
	}
}

func (s *Server) logFailure(ctx context.Context, opID, status string, err error) {
	s.logger.WarnContext(ctx, "privileged operation rejected or failed",
		slog.String("operation_id", opID),
		slog.String("tool", toolSudoExec),
		slog.String("status", status),
		slog.String("error", logging.SanitizeError(err)),
	)
}

func (s *Server) logSuccess(ctx context.Context, opID string, res executor.Result) {
	s.logger.InfoContext(ctx, "privileged operation completed",
		slog.String("operation_id", opID),
		slog.String("tool", toolSudoExec),
		slog.String("status", res.Status),
		slog.Int("exit_code", res.ExitCode),
		slog.Int64("duration_ms", res.DurationMS),
		slog.Bool("timed_out", res.TimedOut),
		slog.Bool("canceled", res.Canceled),
		slog.Bool("truncated", res.Truncated),
		slog.Bool("still_running", res.StillRunning),
	)
}

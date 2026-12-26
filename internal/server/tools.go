// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/validation"
)

const (
	multiRoundTripProtocol = "2026-07-28"
	approvalInputKey       = "approval"
)

// ExecInput defines the MCP tool input schema for sudo_exec.
type ExecInput struct {
	Command string   `json:"command"        jsonschema:"Executable name or absolute path"`
	Args    []string `json:"args,omitempty" jsonschema:"Command arguments without shell expansion"`
}

func (s *Server) handleSudoExec(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ExecInput,
) (*mcp.CallToolResult, executor.Result, error) {
	opID := logging.NewOperationID()
	cmdReq := validation.CommandRequest{Command: input.Command, Args: input.Args}

	if err := s.policy.CheckRequest(cmdReq); err != nil {
		s.logFailure(ctx, opID, "denied", err)

		return nil, executor.Result{}, err
	}

	if usesMultiRoundTrip(req) {
		return s.handleMultiRoundTripExec(ctx, req, opID, cmdReq)
	}

	return s.handleDirectElicitExec(ctx, req, opID, cmdReq)
}

func (s *Server) handleDirectElicitExec(
	ctx context.Context,
	req *mcp.CallToolRequest,
	opID string,
	cmdReq validation.CommandRequest,
) (*mcp.CallToolResult, executor.Result, error) {
	approvalReq := newApprovalRequest(opID, cmdReq)

	proof, err := s.approver.RequestApproval(ctx, newSessionElicitor(req), approvalReq)
	if err != nil {
		s.logFailure(ctx, opID, "denied", err)

		return nil, executor.Result{}, err
	}

	return s.authorizeAndExecute(ctx, opID, cmdReq, proof)
}

func (s *Server) handleMultiRoundTripExec(
	ctx context.Context,
	req *mcp.CallToolRequest,
	opID string,
	cmdReq validation.CommandRequest,
) (*mcp.CallToolResult, executor.Result, error) {
	if !newSessionElicitor(req).SupportsFormElicitation() {
		s.logFailure(ctx, opID, "denied", approval.ErrElicitationUnsupported)

		return nil, executor.Result{}, approval.ErrElicitationUnsupported
	}

	if len(req.Params.InputResponses) == 0 {
		return s.requestMultiRoundTripApproval(ctx, opID, cmdReq)
	}

	return s.completeMultiRoundTripExec(ctx, req, opID, cmdReq)
}

func (s *Server) requestMultiRoundTripApproval(
	ctx context.Context,
	opID string,
	cmdReq validation.CommandRequest,
) (*mcp.CallToolResult, executor.Result, error) {
	approvalReq := newApprovalRequest(opID, cmdReq)

	state, err := s.challenges.Issue(approvalReq.Fingerprint)
	if err != nil {
		s.logFailure(ctx, opID, "denied", err)

		return nil, executor.Result{}, err
	}

	return &mcp.CallToolResult{
		InputRequests: mcp.InputRequestMap{
			approvalInputKey: approval.BuildParams(approvalReq),
		},
		RequestState: state,
	}, executor.Result{}, nil
}

func (s *Server) completeMultiRoundTripExec(
	ctx context.Context,
	req *mcp.CallToolRequest,
	opID string,
	cmdReq validation.CommandRequest,
) (*mcp.CallToolResult, executor.Result, error) {
	proof, err := s.verifyMultiRoundTripProof(req, cmdReq)
	if err != nil {
		s.logFailure(ctx, opID, "denied", err)

		return nil, executor.Result{}, err
	}

	return s.authorizeAndExecute(ctx, opID, cmdReq, proof)
}

func (s *Server) verifyMultiRoundTripProof(
	req *mcp.CallToolRequest,
	cmdReq validation.CommandRequest,
) (authorization.ApprovalProof, error) {
	fingerprint := authorization.Fingerprint(cmdReq)

	if err := s.challenges.Consume(req.Params.RequestState, fingerprint); err != nil {
		return authorization.ApprovalProof{}, err
	}

	elicitRes, ok := req.Params.InputResponses[approvalInputKey].(*mcp.ElicitResult)
	if !ok {
		return authorization.ApprovalProof{}, approval.ErrInvalidResponse
	}

	return approval.EvaluateResult(elicitRes, fingerprint)
}

func (s *Server) authorizeAndExecute(
	ctx context.Context,
	opID string,
	cmdReq validation.CommandRequest,
	proof authorization.ApprovalProof,
) (*mcp.CallToolResult, executor.Result, error) {
	authorized, err := s.policy.Authorize(cmdReq, proof)
	if err != nil {
		s.logFailure(ctx, opID, "denied", err)

		return nil, executor.Result{}, err
	}

	return s.executeApproved(ctx, opID, authorized)
}

func (s *Server) executeApproved(
	ctx context.Context,
	opID string,
	authorized authorization.AuthorizedCommand,
) (*mcp.CallToolResult, executor.Result, error) {
	loaded, err := config.Load(s.sys)
	if err != nil {
		s.logFailure(ctx, opID, "config_error", err)

		return nil, executor.Result{}, err
	}
	defer loaded.Password.Clear()

	res, err := s.exec.Execute(ctx, authorized, loaded)
	if err != nil {
		s.logFailure(ctx, opID, "exec_error", err)

		return nil, executor.Result{}, err
	}

	s.logSuccess(ctx, opID, res)

	return nil, res, nil
}

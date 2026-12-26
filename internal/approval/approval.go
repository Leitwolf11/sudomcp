// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package approval enforces mandatory per-operation user approval through MCP Elicitation.
package approval

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/authorization"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrElicitationUnsupported indicates the MCP client does not support form elicitation.
	ErrElicitationUnsupported sentinelError = "client does not support MCP form elicitation"
	// ErrApprovalDeclined indicates the user declined or answered negatively.
	ErrApprovalDeclined sentinelError = "user declined privileged execution"
	// ErrApprovalCanceled indicates the user canceled or disconnected during approval.
	ErrApprovalCanceled sentinelError = "approval request was canceled"
	// ErrApprovalTimedOut indicates the approval request exceeded its deadline.
	ErrApprovalTimedOut sentinelError = "approval request timed out"
	// ErrInvalidResponse indicates an invalid or incomplete elicitation response.
	ErrInvalidResponse sentinelError = "invalid elicitation approval response"

	// DefaultTimeout is the maximum time allowed for a user to respond to an approval prompt.
	DefaultTimeout = 120 * time.Second

	elicitModeForm  = "form"
	actionAccept    = "accept"
	actionDecline   = "decline"
	actionCancel    = "cancel"
	fieldApproved   = "approved"
	defaultPrivDesc = "root (via sudo)"
)

// Elicitor abstracts the MCP session capability check and elicitation request.
type Elicitor interface {
	SupportsFormElicitation() bool
	Elicit(ctx context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error)
}

// Request describes the exact privileged operation presented for user approval.
type Request struct {
	OperationID    string
	Command        string
	PrivilegeLevel string
	Fingerprint    string
	Args           []string
	// Warnings are shown before everything else.
	Warnings []string
}

// Approver requests explicit, non-cached approval for every privileged command.
type Approver struct {
	timeout time.Duration
}

// NewApprover creates an Approver with the given timeout (or DefaultTimeout if non-positive).
func NewApprover(timeout time.Duration) Approver {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}

	return Approver{timeout: timeout}
}

// Timeout returns the configured approval deadline.
func (a Approver) Timeout() time.Duration {
	if a.timeout <= 0 {
		return DefaultTimeout
	}

	return a.timeout
}

// RequestApproval prompts the MCP client via Form Mode Elicitation and fails closed.
func (a Approver) RequestApproval(
	ctx context.Context,
	elicitor Elicitor,
	req *Request,
) (authorization.ApprovalProof, error) {
	if req == nil || elicitor == nil || !elicitor.SupportsFormElicitation() {
		return authorization.ApprovalProof{}, ErrElicitationUnsupported
	}

	elicitCtx, cancel := context.WithTimeout(ctx, a.Timeout())
	defer cancel()

	res, err := elicitor.Elicit(elicitCtx, BuildParams(req))
	if err != nil {
		return authorization.ApprovalProof{}, classifyElicitError(elicitCtx, err)
	}

	return EvaluateResult(res, req.Fingerprint)
}

// EvaluateResult validates an MCP Elicitation result using a fail-closed policy.
func EvaluateResult(
	res *mcp.ElicitResult,
	fingerprint string,
) (authorization.ApprovalProof, error) {
	if res == nil {
		return authorization.ApprovalProof{}, ErrInvalidResponse
	}

	if res.Action == actionAccept {
		return checkAcceptedContent(res.Content, fingerprint)
	}

	return authorization.ApprovalProof{}, rejectActionError(res.Action)
}

func classifyElicitError(ctx context.Context, err error) error {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return fmt.Errorf("%w: %w", ErrApprovalTimedOut, err)
	}

	if errors.Is(err, context.Canceled) || errors.Is(ctx.Err(), context.Canceled) {
		return fmt.Errorf("%w: %w", ErrApprovalCanceled, err)
	}

	return fmt.Errorf("%w: %w", ErrInvalidResponse, err)
}

func rejectActionError(action string) error {
	if action == actionDecline {
		return ErrApprovalDeclined
	}

	if action == actionCancel {
		return ErrApprovalCanceled
	}

	return ErrInvalidResponse
}

func checkAcceptedContent(
	content map[string]any,
	fingerprint string,
) (authorization.ApprovalProof, error) {
	if content == nil {
		return authorization.ApprovalProof{}, ErrInvalidResponse
	}

	approved, ok := content[fieldApproved].(bool)
	if !ok {
		return authorization.ApprovalProof{}, ErrInvalidResponse
	}

	if !approved {
		return authorization.ApprovalProof{}, ErrApprovalDeclined
	}

	return authorization.ApprovalProof{
		Fingerprint: fingerprint,
		Approved:    true,
	}, nil
}

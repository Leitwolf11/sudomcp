// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package approval_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
)

const (
	errTransportBroken = testError("transport broken")
	testActionAccept   = "accept"
	testFieldApproved  = "approved"
)

type testError string

func (e testError) Error() string {
	return string(e)
}

type rejectionCase struct {
	res     *mcp.ElicitResult
	wantErr error
	name    string
}

func TestApproverTimeoutDefaults(t *testing.T) {
	t.Parallel()

	if got := approval.NewApprover(0).Timeout(); got != approval.DefaultTimeout {
		t.Fatalf("got %v, want %v", got, approval.DefaultTimeout)
	}

	var zero approval.Approver
	if got := zero.Timeout(); got != approval.DefaultTimeout {
		t.Fatalf("got %v, want %v", got, approval.DefaultTimeout)
	}
}

func TestRequestApprovalApproved(t *testing.T) {
	t.Parallel()

	var captured *mcp.ElicitParams

	elicitor := acceptElicitor(&captured)
	req := sampleApprovalRequest()

	proof, err := approval.NewApprover(time.Second).RequestApproval(t.Context(), elicitor, req)
	if err != nil || !proof.Approved || proof.Fingerprint != req.Fingerprint {
		t.Fatalf("unexpected approval result: proof=%+v err=%v", proof, err)
	}

	assertPromptDetails(t, captured)
}

func TestRequestApprovalRejections(t *testing.T) {
	t.Parallel()

	for _, tc := range rejectionCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			assertElicitOutcome(t, tc.res, nil, tc.wantErr)
		})
	}
}

func TestRequestApprovalUnsupportedAndErrors(t *testing.T) {
	t.Parallel()

	approver := approval.NewApprover(time.Second)
	req := &approval.Request{Command: "uname"}

	_, err := approver.RequestApproval(t.Context(), nil, req)
	if !errors.Is(err, approval.ErrElicitationUnsupported) {
		t.Fatalf("expected ErrElicitationUnsupported, got %v", err)
	}

	assertElicitOutcome(t, nil, context.DeadlineExceeded, approval.ErrApprovalTimedOut)
	assertElicitOutcome(t, nil, context.Canceled, approval.ErrApprovalCanceled)
	assertElicitOutcome(t, nil, errTransportBroken, approval.ErrInvalidResponse)
}

func acceptElicitor(captured **mcp.ElicitParams) stubElicitor {
	return stubElicitor{
		supported: true,
		elicitFn: func(_ context.Context, params *mcp.ElicitParams) (*mcp.ElicitResult, error) {
			*captured = params

			return &mcp.ElicitResult{
				Action:  testActionAccept,
				Content: map[string]any{testFieldApproved: true},
			}, nil
		},
	}
}

func sampleApprovalRequest() *approval.Request {
	return &approval.Request{
		OperationID: "op-1",
		Command:     "pacman",
		Args:        []string{"-S", "firefox"},
		Fingerprint: "fp-123",
		Warnings:    []string{"look twice"},
	}
}

func rejectionCases() []rejectionCase {
	cases := []rejectionCase{
		{name: "nil-result", res: nil, wantErr: approval.ErrInvalidResponse},
		{name: "decline", res: actionResult("decline"), wantErr: approval.ErrApprovalDeclined},
		{name: "cancel", res: actionResult("cancel"), wantErr: approval.ErrApprovalCanceled},
		{name: "unknown", res: actionResult("other"), wantErr: approval.ErrInvalidResponse},
		{
			name:    "nil-content",
			res:     actionResult(testActionAccept),
			wantErr: approval.ErrInvalidResponse,
		},
		{name: "wrong-type", res: elicitWith("yes"), wantErr: approval.ErrInvalidResponse},
		{name: "negative", res: elicitWith(false), wantErr: approval.ErrApprovalDeclined},
	}

	return cases
}

func actionResult(action string) *mcp.ElicitResult {
	return &mcp.ElicitResult{Action: action}
}

func elicitWith(val any) *mcp.ElicitResult {
	return &mcp.ElicitResult{
		Action:  testActionAccept,
		Content: map[string]any{testFieldApproved: val},
	}
}

func assertPromptDetails(t *testing.T, params *mcp.ElicitParams) {
	t.Helper()

	if params == nil || params.Mode != "form" {
		t.Fatalf("expected form mode params, got %+v", params)
	}

	if !strings.HasPrefix(params.Message, "WARNING: look twice\n") {
		t.Fatalf("the warning must come first: %s", params.Message)
	}

	required := []string{
		"sudo_exec",
		"pacman",
		"firefox",
		"root (via sudo)",
		"Security implications",
	}
	for _, token := range required {
		if !strings.Contains(params.Message, token) {
			t.Fatalf("approval message missing %q: %s", token, params.Message)
		}
	}
}

func assertElicitOutcome(t *testing.T, res *mcp.ElicitResult, elicitErr, wantErr error) {
	t.Helper()

	elicitor := stubElicitor{
		supported: true,
		elicitFn: func(_ context.Context, _ *mcp.ElicitParams) (*mcp.ElicitResult, error) {
			return res, elicitErr
		},
	}

	_, err := approval.NewApprover(time.Second).
		RequestApproval(t.Context(), elicitor, &approval.Request{Command: "id"})
	if !errors.Is(err, wantErr) {
		t.Fatalf("got error %v, want %v", err, wantErr)
	}
}

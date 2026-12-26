// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package authorization_test

import (
	"errors"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/validation"
)

const (
	testPkgArg    = "firefox"
	testPacmanCmd = "pacman"
)

func TestPolicyCheckRequestAllowsSafeCommands(t *testing.T) {
	t.Parallel()

	policy := authorization.NewPolicy()
	req := validation.CommandRequest{Command: "systemctl", Args: []string{"status", "sshd"}}

	if err := policy.CheckRequest(req); err != nil {
		t.Fatalf("expected allowed command, got %v", err)
	}
}

func TestPolicyCheckRequestRejectsMalformedCommands(t *testing.T) {
	t.Parallel()

	policy := authorization.NewPolicy()
	malformed := []string{"", "./local", "/usr/bin/../bin/id", " id", ".."}

	for _, cmd := range malformed {
		t.Run(cmd, func(t *testing.T) {
			t.Parallel()
			assertForbidden(t, policy, cmd)
		})
	}
}

func TestPolicyAuthorizeAndImmutability(t *testing.T) {
	t.Parallel()

	policy := authorization.NewPolicy()
	req := validation.CommandRequest{Command: testPacmanCmd, Args: []string{"-S", testPkgArg}}
	fp := authorization.Fingerprint(req)

	auth, err := policy.Authorize(req, authorization.ApprovalProof{Approved: true, Fingerprint: fp})
	if err != nil {
		t.Fatalf("unexpected authorize error: %v", err)
	}

	assertImmutableCommand(t, req, auth, fp)
}

func TestPolicyAuthorizeRejectsInvalidProofs(t *testing.T) {
	t.Parallel()

	req := validation.CommandRequest{Command: testPacmanCmd, Args: []string{"-S", testPkgArg}}
	otherReq := validation.CommandRequest{Command: testPacmanCmd, Args: []string{"-S", "curl"}}

	assertAuthorizeError(t, req, authorization.ApprovalProof{}, authorization.ErrApprovalRequired)
	assertAuthorizeError(
		t,
		req,
		authorization.ApprovalProof{
			Approved:    true,
			Fingerprint: authorization.Fingerprint(otherReq),
		},
		authorization.ErrApprovalMismatch,
	)
	assertAuthorizeError(
		t,
		validation.CommandRequest{Command: "../bash"},
		authorization.ApprovalProof{Approved: true, Fingerprint: "any"},
		authorization.ErrCommandForbidden,
	)
}

func TestFingerprintDistinguishesBoundaries(t *testing.T) {
	t.Parallel()

	first := authorization.Fingerprint(validation.CommandRequest{
		Command: "cmd",
		Args:    []string{"ab", "c"},
	})
	second := authorization.Fingerprint(validation.CommandRequest{
		Command: "cmd",
		Args:    []string{"a", "bc"},
	})

	if first == second {
		t.Fatal("expected distinct fingerprints for different argument boundaries")
	}
}

func assertForbidden(t *testing.T, policy authorization.Policy, cmd string) {
	t.Helper()

	err := policy.CheckRequest(validation.CommandRequest{Command: cmd})
	if !errors.Is(err, authorization.ErrCommandForbidden) {
		t.Fatalf("expected ErrCommandForbidden for %q, got %v", cmd, err)
	}
}

func assertImmutableCommand(
	t *testing.T,
	req validation.CommandRequest,
	auth authorization.AuthorizedCommand,
	fp string,
) {
	t.Helper()

	req.Args[0] = "mutated"
	argsCopy := auth.Args()
	argsCopy[1] = "mutated"

	if auth.Command() != testPacmanCmd || auth.Fingerprint() != fp {
		t.Fatalf("unexpected command metadata: %+v", auth)
	}

	if auth.Args()[0] != "-S" || auth.Args()[1] != testPkgArg {
		t.Fatalf("authorized args mutated unexpectedly: %+v", auth.Args())
	}
}

func assertAuthorizeError(
	t *testing.T,
	req validation.CommandRequest,
	proof authorization.ApprovalProof,
	wantErr error,
) {
	t.Helper()

	_, err := authorization.NewPolicy().Authorize(req, proof)
	if !errors.Is(err, wantErr) {
		t.Fatalf("Authorize error = %v, want %v", err, wantErr)
	}
}

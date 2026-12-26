// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package authorization enforces SudoMCP command policy and approval binding.
package authorization

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"slices"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrCommandForbidden indicates a command violates SudoMCP execution policy.
	ErrCommandForbidden sentinelError = "command forbidden by policy"
	// ErrApprovalRequired indicates that valid user approval is missing or rejected.
	ErrApprovalRequired sentinelError = "explicit user approval required"
	// ErrApprovalMismatch indicates that approval does not match the exact requested operation.
	ErrApprovalMismatch sentinelError = "approval does not match requested operation"

	uint64ByteLen = 8
)

// ApprovalProof captures the outcome of an explicit user approval decision.
type ApprovalProof struct {
	Fingerprint string
	Approved    bool
}

// AuthorizedCommand is an immutable, policy-checked, user-approved command.
type AuthorizedCommand struct {
	command     string
	fingerprint string
	args        []string
}

// Command returns the validated command executable name or path.
func (a AuthorizedCommand) Command() string {
	return a.command
}

// Args returns a defensive copy of the approved argument list.
func (a AuthorizedCommand) Args() []string {
	return slices.Clone(a.args)
}

// Fingerprint returns the cryptographic operation binding digest.
func (a AuthorizedCommand) Fingerprint() string {
	return a.fingerprint
}

// Policy enforces input rules and operation-bound approvals.
type Policy struct{}

// NewPolicy creates a SudoMCP authorization policy instance.
func NewPolicy() Policy {
	return Policy{}
}

// CheckRequest validates the form of a command. Which programs may run is the user's decision:
// a list of forbidden names is easy to get around and would promise a safety that is not there.
func (Policy) CheckRequest(req validation.CommandRequest) error {
	if err := validation.ValidateCommand(req); err != nil {
		return fmt.Errorf("%w: %w", ErrCommandForbidden, err)
	}

	return nil
}

// Fingerprint computes a canonical SHA-256 digest binding command and arguments.
func Fingerprint(req validation.CommandRequest) string {
	buf := appendLengthPrefixed(nil, req.Command)

	for _, arg := range req.Args {
		buf = appendLengthPrefixed(buf, arg)
	}

	sum := sha256.Sum256(buf)

	return hex.EncodeToString(sum[:])
}

// Authorize verifies both policy compliance and exact approval binding.
func (p Policy) Authorize(
	req validation.CommandRequest,
	proof ApprovalProof,
) (AuthorizedCommand, error) {
	if err := p.CheckRequest(req); err != nil {
		return AuthorizedCommand{}, err
	}

	return bindApproval(req, proof)
}

func bindApproval(req validation.CommandRequest, proof ApprovalProof) (AuthorizedCommand, error) {
	if !proof.Approved {
		return AuthorizedCommand{}, ErrApprovalRequired
	}

	expected := Fingerprint(req)
	if proof.Fingerprint == "" || proof.Fingerprint != expected {
		return AuthorizedCommand{}, ErrApprovalMismatch
	}

	return AuthorizedCommand{
		command:     req.Command,
		fingerprint: expected,
		args:        slices.Clone(req.Args),
	}, nil
}

func appendLengthPrefixed(dst []byte, value string) []byte {
	var lenBuf [uint64ByteLen]byte

	binary.BigEndian.PutUint64(lenBuf[:], uint64(len(value)))
	dst = append(dst, lenBuf[:]...)

	return append(dst, value...)
}

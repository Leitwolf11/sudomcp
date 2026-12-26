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

type stubElicitor struct {
	elicitFn  func(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error)
	supported bool
}

func (s stubElicitor) SupportsFormElicitation() bool {
	return s.supported
}

func (s stubElicitor) Elicit(
	ctx context.Context,
	params *mcp.ElicitParams,
) (*mcp.ElicitResult, error) {
	return s.elicitFn(ctx, params)
}

const (
	challengeTTL     = 5 * time.Second
	maxChallengeLoop = 64
)

func TestChallengeStoreIssueConsumeAndReplay(t *testing.T) {
	t.Parallel()

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	store := approval.NewChallengeStore(challengeTTL, func() time.Time { return now })

	token := mustIssue(t, store, "fp-one")
	assertInvalidChallengeConsume(t, store, token, "fp-wrong")

	if err := store.Consume(token, "fp-one"); err != nil {
		t.Fatalf("expected valid consume, got %v", err)
	}

	assertInvalidChallengeConsume(t, store, token, "fp-one")
}

func TestChallengeStoreExpiryAndMalformedTokens(t *testing.T) {
	t.Parallel()

	current := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	store := approval.NewChallengeStore(challengeTTL, func() time.Time { return current })
	token := mustIssue(t, store, "fp-exp")

	current = current.Add(challengeTTL + time.Second)

	if err := store.Consume(token, "fp-exp"); !errors.Is(err, approval.ErrApprovalTimedOut) {
		t.Fatalf("expected ErrApprovalTimedOut, got %v", err)
	}

	assertInvalidChallengeConsume(t, store, "", "fp-exp")
	assertInvalidChallengeConsume(t, store, "missing-dot", "fp-exp")
	assertInvalidChallengeConsume(t, store, "id.bad-signature", "fp-exp")
}

func TestChallengeStoreBoundsAndDefaults(t *testing.T) {
	t.Parallel()

	defaults := approval.NewChallengeStore(0, nil)
	if _, err := defaults.Issue(""); !errors.Is(err, approval.ErrInvalidResponse) {
		t.Fatalf("expected empty fingerprint rejection, got %v", err)
	}

	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	store := approval.NewChallengeStore(challengeTTL, func() time.Time { return now })
	fillChallengeStore(t, store)

	if _, err := store.Issue("fp"); !errors.Is(err, approval.ErrInvalidResponse) {
		t.Fatalf("expected capacity limit error, got %v", err)
	}

	now = now.Add(challengeTTL + time.Second)
	_ = mustIssue(t, store, "fp")
}

func fillChallengeStore(t *testing.T, store *approval.ChallengeStore) {
	t.Helper()

	for range maxChallengeLoop {
		_ = mustIssue(t, store, "fp")
	}
}

func mustIssue(t *testing.T, store *approval.ChallengeStore, fp string) string {
	t.Helper()

	token, err := store.Issue(fp)
	if err != nil || !strings.Contains(token, ".") {
		t.Fatalf("unexpected token: %q err=%v", token, err)
	}

	return token
}

func assertInvalidChallengeConsume(
	t *testing.T,
	store *approval.ChallengeStore,
	token string,
	fp string,
) {
	t.Helper()

	if err := store.Consume(token, fp); !errors.Is(err, approval.ErrInvalidResponse) {
		t.Fatalf("Consume(%q) = %v, want ErrInvalidResponse", token, err)
	}
}

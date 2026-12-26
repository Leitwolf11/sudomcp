// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package approval

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

const (
	hmacKeyBytes      = 32
	challengeIDBytes  = 16
	maxPendingEntries = 64
	stateTokenPartNum = 2
	stateDelimiter    = "."
)

type pendingChallenge struct {
	expiresAt   time.Time
	fingerprint string
}

// ChallengeStore issues and consumes single-use, HMAC-authenticated state tokens.
type ChallengeStore struct {
	now     func() time.Time
	pending map[string]pendingChallenge
	key     []byte
	ttl     time.Duration
	mu      sync.Mutex
}

// NewChallengeStore creates a ChallengeStore with a random ephemeral HMAC key.
func NewChallengeStore(ttl time.Duration, now func() time.Time) *ChallengeStore {
	if ttl <= 0 {
		ttl = DefaultTimeout
	}

	if now == nil {
		now = time.Now
	}

	key := make([]byte, hmacKeyBytes)
	if _, err := rand.Read(key); err != nil {
		// crypto/rand.Read fails only on catastrophic OS entropy failure.
		clear(key)
	}

	return &ChallengeStore{
		now:     now,
		pending: make(map[string]pendingChallenge),
		key:     key,
		ttl:     ttl,
	}
}

// Issue creates a single-use signed state token bound to fingerprint.
func (s *ChallengeStore) Issue(fingerprint string) (string, error) {
	if fingerprint == "" {
		return "", ErrInvalidResponse
	}

	idBytes := make([]byte, challengeIDBytes)
	if _, err := rand.Read(idBytes); err != nil {
		return "", fmt.Errorf("%w: failed to generate challenge", ErrInvalidResponse)
	}

	id := hex.EncodeToString(idBytes)

	return s.storeChallenge(id, fingerprint)
}

type parsedStateToken struct {
	id  string
	sig string
	ok  bool
}

// Consume validates, consumes once, and verifies fingerprint binding for stateToken.
func (s *ChallengeStore) Consume(stateToken, fingerprint string) error {
	tok := splitStateToken(stateToken)
	if !tok.ok || !s.verifySignature(tok.id, fingerprint, tok.sig) {
		return ErrInvalidResponse
	}

	return s.takeChallenge(tok.id, fingerprint)
}

func (s *ChallengeStore) storeChallenge(id, fingerprint string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.now()
	s.purgeExpiredLocked(now)

	if len(s.pending) >= maxPendingEntries {
		return "", fmt.Errorf("%w: too many pending approval requests", ErrInvalidResponse)
	}

	s.pending[id] = pendingChallenge{
		fingerprint: fingerprint,
		expiresAt:   now.Add(s.ttl),
	}

	return id + stateDelimiter + s.sign(id, fingerprint), nil
}

func (s *ChallengeStore) takeChallenge(id, fingerprint string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entry, exists := s.pending[id]
	if !exists {
		return ErrInvalidResponse
	}

	delete(s.pending, id)

	return s.checkChallengeEntry(entry, fingerprint)
}

func (s *ChallengeStore) checkChallengeEntry(entry pendingChallenge, fingerprint string) error {
	if s.now().After(entry.expiresAt) {
		return ErrApprovalTimedOut
	}

	if entry.fingerprint != fingerprint {
		return ErrInvalidResponse
	}

	return nil
}

func (s *ChallengeStore) purgeExpiredLocked(now time.Time) {
	for id, entry := range s.pending {
		if now.After(entry.expiresAt) {
			delete(s.pending, id)
		}
	}
}

func (s *ChallengeStore) sign(id, fingerprint string) string {
	mac := hmac.New(sha256.New, s.key)
	writeMAC(mac, id)
	writeMAC(mac, stateDelimiter)
	writeMAC(mac, fingerprint)

	return hex.EncodeToString(mac.Sum(nil))
}

func (s *ChallengeStore) verifySignature(id, fingerprint, sig string) bool {
	expected := s.sign(id, fingerprint)

	return hmac.Equal([]byte(sig), []byte(expected))
}

func writeMAC(mac io.Writer, text string) {
	if _, err := io.WriteString(mac, text); err != nil {
		return
	}
}

func splitStateToken(token string) parsedStateToken {
	parts := strings.Split(token, stateDelimiter)
	if len(parts) != stateTokenPartNum || parts[0] == "" || parts[1] == "" {
		return parsedStateToken{}
	}

	return parsedStateToken{id: parts[0], sig: parts[1], ok: true}
}

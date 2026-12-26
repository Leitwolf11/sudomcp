// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package executor

import "sync"

// limitedBuffer caps stored bytes while continuing to drain writers to avoid deadlocks.
type limitedBuffer struct {
	data      []byte
	maxBytes  int
	truncated bool
	mu        sync.Mutex
}

func newLimitedBuffer(maxBytes int) *limitedBuffer {
	return &limitedBuffer{maxBytes: maxBytes}
}

// Write appends up to maxBytes into the buffer and silently discards excess data.
func (b *limitedBuffer) Write(chunk []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	remaining := b.maxBytes - len(b.data)
	if remaining <= 0 {
		b.markTruncated(len(chunk))

		return len(chunk), nil
	}

	return b.appendChunk(chunk, remaining), nil
}

// String returns the captured output bytes as a string.
func (b *limitedBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return string(b.data)
}

// Truncated reports whether any output bytes exceeded maxBytes.
func (b *limitedBuffer) Truncated() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	return b.truncated
}

// Reset forgets everything written so far.
func (b *limitedBuffer) Reset() {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.data = nil
	b.truncated = false
}

func (b *limitedBuffer) appendChunk(chunk []byte, remaining int) int {
	if len(chunk) > remaining {
		b.data = append(b.data, chunk[:remaining]...)
		b.truncated = true

		return len(chunk)
	}

	b.data = append(b.data, chunk...)

	return len(chunk)
}

func (b *limitedBuffer) markTruncated(written int) {
	if written > 0 {
		b.truncated = true
	}
}

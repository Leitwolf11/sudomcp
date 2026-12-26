// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"encoding/json"
	"log/slog"
)

const redactedSecret = "[REDACTED]"

// Secret wraps sensitive credential bytes so they cannot leak through logs or formatting.
type Secret struct {
	value []byte
}

// NewSecret stores a defensive copy of sensitive bytes.
func NewSecret(raw []byte) Secret {
	copied := make([]byte, len(raw))
	copy(copied, raw)

	return Secret{value: copied}
}

// Bytes returns a fresh copy of the underlying secret bytes.
// Callers must zero the returned slice with ZeroBytes as soon as possible.
func (s Secret) Bytes() []byte {
	copied := make([]byte, len(s.value))
	copy(copied, s.value)

	return copied
}

// Clear overwrites the backing secret bytes with zeros in place.
func (s Secret) Clear() {
	ZeroBytes(s.value)
}

// String implements fmt.Stringer without exposing credential data.
func (Secret) String() string {
	return redactedSecret
}

// GoString implements fmt.GoStringer without exposing credential data.
func (Secret) GoString() string {
	return redactedSecret
}

// LogValue implements slog.LogValuer without exposing credential data.
func (Secret) LogValue() slog.Value {
	return slog.StringValue(redactedSecret)
}

// MarshalJSON implements json.Marshaler without exposing credential data.
func (Secret) MarshalJSON() ([]byte, error) {
	data, err := json.Marshal(redactedSecret)
	if err != nil {
		return nil, wrapError(ErrInvalidConfig, err)
	}

	return data, nil
}

// ZeroBytes overwrites every byte of data with zero.
func ZeroBytes(data []byte) {
	clear(data)
}

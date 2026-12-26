// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
)

const (
	// MaxConfigBytes bounds the maximum allowed size of config.json.
	MaxConfigBytes = 16 * 1024

	jsonKeyPass = "password"
	jsonKeySudo = "sudo"
	jsonKeyTime = "timeout"
)

// RawConfig holds parsed JSON configuration fields before credential resolution.
type RawConfig struct {
	Password string
	Sudo     string
	Timeout  string
}

type parseState struct {
	seenPassword bool
	seenSudo     bool
	seenTimeout  bool
}

// ParseJSON strictly decodes config.json, rejecting unknown, duplicate, or trailing content.
func ParseJSON(data []byte) (RawConfig, error) {
	if len(data) == 0 || len(data) > MaxConfigBytes {
		return RawConfig{}, fmt.Errorf("%w: size out of bounds", ErrInvalidConfig)
	}

	decoder := json.NewDecoder(bytes.NewReader(data))

	return decodeObject(decoder)
}

func decodeObject(decoder *json.Decoder) (RawConfig, error) {
	if err := expectDelim(decoder, '{'); err != nil {
		return RawConfig{}, err
	}

	raw, state, err := decodeFields(decoder)
	if err != nil {
		return RawConfig{}, err
	}

	return finalizeConfig(decoder, raw, state)
}

func decodeFields(decoder *json.Decoder) (RawConfig, parseState, error) {
	var (
		raw   RawConfig
		state parseState
	)

	for decoder.More() {
		if err := decodeField(decoder, &raw, &state); err != nil {
			return RawConfig{}, parseState{}, err
		}
	}

	return raw, state, nil
}

func decodeField(decoder *json.Decoder, raw *RawConfig, state *parseState) error {
	key, err := readStringToken(decoder)
	if err != nil {
		return err
	}

	value, err := readStringToken(decoder)
	if err != nil {
		return fmt.Errorf("%w: property %q must be a string", ErrInvalidConfig, key)
	}

	return assignField(key, value, raw, state)
}

func assignField(key, value string, raw *RawConfig, state *parseState) error {
	switch key {
	case jsonKeyPass:
		return assignPassword(value, raw, state)
	case jsonKeySudo:
		return assignSudo(value, raw, state)
	case jsonKeyTime:
		return assignTimeout(value, raw, state)
	default:
		return fmt.Errorf("%w: unknown property %q", ErrInvalidConfig, key)
	}
}

func assignPassword(value string, raw *RawConfig, state *parseState) error {
	if state.seenPassword {
		return fmt.Errorf("%w: duplicate property %q", ErrInvalidConfig, jsonKeyPass)
	}

	state.seenPassword = true
	raw.Password = value

	return nil
}

func assignSudo(value string, raw *RawConfig, state *parseState) error {
	if state.seenSudo {
		return fmt.Errorf("%w: duplicate property %q", ErrInvalidConfig, jsonKeySudo)
	}

	state.seenSudo = true
	raw.Sudo = value

	return nil
}

func assignTimeout(value string, raw *RawConfig, state *parseState) error {
	if state.seenTimeout {
		return fmt.Errorf("%w: duplicate property %q", ErrInvalidConfig, jsonKeyTime)
	}

	state.seenTimeout = true
	raw.Timeout = value

	return nil
}

func finalizeConfig(decoder *json.Decoder, raw RawConfig, state parseState) (RawConfig, error) {
	if err := expectDelim(decoder, '}'); err != nil {
		return RawConfig{}, err
	}

	if err := ensureEOF(decoder); err != nil {
		return RawConfig{}, err
	}

	if !state.seenPassword {
		raw.Password = DefaultPassword
	}

	return raw, nil
}

func expectDelim(decoder *json.Decoder, expected json.Delim) error {
	tok, err := decoder.Token()
	if err != nil {
		return fmt.Errorf("%w: malformed JSON syntax", ErrInvalidConfig)
	}

	delim, ok := tok.(json.Delim)
	if !ok || delim != expected {
		return fmt.Errorf("%w: expected JSON object", ErrInvalidConfig)
	}

	return nil
}

func readStringToken(decoder *json.Decoder) (string, error) {
	tok, err := decoder.Token()
	if err != nil {
		return "", fmt.Errorf("%w: malformed JSON syntax", ErrInvalidConfig)
	}

	value, ok := tok.(string)
	if !ok {
		return "", fmt.Errorf("%w: expected JSON string", ErrInvalidConfig)
	}

	return value, nil
}

func ensureEOF(decoder *json.Decoder) error {
	_, err := decoder.Token()
	if errors.Is(err, io.EOF) {
		return nil
	}

	return fmt.Errorf("%w: unexpected trailing JSON content", ErrInvalidConfig)
}

// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"fmt"
	"strings"

	"github.com/leitwolf11/sudomcp/internal/validation"
)

// PasswordSource says where the password of the user is kept.
type PasswordSource string

const (
	// SourceKeyring is the keyring of the desktop, reached through the Secret Service.
	SourceKeyring PasswordSource = "keyring"
	// SourceEnvironment is an environment variable of the server.
	SourceEnvironment PasswordSource = "environment"
	// SourceConfigFile is config.json itself, in plain text.
	SourceConfigFile PasswordSource = "config_file"

	exprSuffix = ")"
)

// passwordSpec is the parsed "password" property. For SourceConfigFile, literal is the password.
type passwordSpec struct {
	source  PasswordSource
	name    string
	literal string
}

func parsePasswordSpec(raw string) (passwordSpec, error) {
	if raw == "" {
		return passwordSpec{}, fmt.Errorf("%w: password must not be empty", ErrInvalidPassword)
	}

	if rest, found := strings.CutPrefix(raw, "Keyring("); found {
		return parseExpression(SourceKeyring, rest, validation.ValidateKeyringName)
	}

	if rest, found := strings.CutPrefix(raw, "Environment("); found {
		return parseExpression(SourceEnvironment, rest, validation.ValidateEnvName)
	}

	return passwordSpec{source: SourceConfigFile, literal: raw}, nil
}

func parseExpression(
	source PasswordSource,
	rest string,
	validate func(string) error,
) (passwordSpec, error) {
	name, closed := strings.CutSuffix(rest, exprSuffix)
	if !closed {
		return passwordSpec{}, fmt.Errorf("%w: missing %q", ErrInvalidPassword, exprSuffix)
	}

	if err := validate(name); err != nil {
		return passwordSpec{}, fmt.Errorf("%w: invalid %s name", ErrInvalidPassword, source)
	}

	return passwordSpec{source: source, name: name}, nil
}

// envName names the variable that must not reach the commands, if the password is in one.
func (p passwordSpec) envName() string {
	if p.source != SourceEnvironment {
		return ""
	}

	return p.name
}

func (p passwordSpec) resolve(sys System) (Secret, error) {
	if p.source == SourceKeyring {
		return p.readKeyring(sys)
	}

	if p.source == SourceEnvironment {
		return p.readEnvironment(sys)
	}

	return NewSecret([]byte(p.literal)), nil
}

func (p passwordSpec) readKeyring(sys System) (Secret, error) {
	if sys.ReadKeyring == nil {
		return Secret{}, fmt.Errorf("%w: keyring unavailable", ErrInvalidPassword)
	}

	value, err := sys.ReadKeyring(p.name)
	if err != nil {
		return Secret{}, wrapError(ErrInvalidPassword, err)
	}

	return NewSecret([]byte(value)), nil
}

func (p passwordSpec) readEnvironment(sys System) (Secret, error) {
	if sys.LookupEnv == nil {
		return Secret{}, fmt.Errorf("%w: environment lookup unavailable", ErrInvalidPassword)
	}

	value, found := sys.LookupEnv(p.name)
	if !found || value == "" {
		return Secret{}, fmt.Errorf(
			"%w: environment variable %q is unset or empty", ErrInvalidPassword, p.name,
		)
	}

	return NewSecret([]byte(value)), nil
}

func (p passwordSpec) checkEnvironment(sys System) error {
	if p.source != SourceEnvironment {
		return nil
	}

	secret, err := p.readEnvironment(sys)
	secret.Clear()

	return err
}

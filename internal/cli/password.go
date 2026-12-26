// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli

import (
	"bytes"
	"context"
	"io"
	"os"
	"time"

	"github.com/spf13/cobra"

	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
)

const (
	// ErrOtherSource indicates that config.json does not take the password from the keyring.
	ErrOtherSource sentinelError = "config.json takes the password from elsewhere; " +
		"set \"password\" to Keyring(sudomcp) or remove it"
	// ErrPasswordRefused indicates that sudo did not accept the password.
	//nolint:gosec // G101: a message, not a password.
	ErrPasswordRefused sentinelError = "sudo did not accept the password; nothing was stored"
	// ErrEmptyPassword indicates that no password was typed.
	ErrEmptyPassword sentinelError = "no password was typed; nothing was stored"

	verifyTimeout = 30 * time.Second
)

func newPasswordCommand(env *Env) *cobra.Command {
	parent := &cobra.Command{
		Use:   "password",
		Short: "Manage the password in the keyring",
		Args:  cobra.NoArgs,
	}
	parent.AddCommand(
		&cobra.Command{
			Use:   "set",
			Short: "Ask for your password, check it with sudo and store it in the keyring",
			Long: "Asks for the password that sudo wants from you, usually your own, checks it\n" +
				"with sudo and stores it in the keyring. It is read from the terminal only,\n" +
				"never from an argument or a pipe.",
			Args: cobra.NoArgs,
			RunE: func(cmd *cobra.Command, _ []string) error { return setPassword(cmd, env) },
		},
		&cobra.Command{
			Use:   "delete",
			Short: "Remove the password from the keyring",
			Args:  cobra.NoArgs,
			RunE:  func(cmd *cobra.Command, _ []string) error { return deletePassword(cmd, env) },
		},
	)

	return parent
}

func setPassword(cmd *cobra.Command, env *Env) error {
	settings, err := keyringSettings(env)
	if err != nil {
		return err
	}

	password, err := env.ReadPassword(cmd.Context(), "Password for sudo: ")
	defer config.ZeroBytes(password)

	if err != nil {
		return err
	}

	if err := verifyPassword(cmd.Context(), env, settings.SudoPath, password); err != nil {
		return err
	}

	if err := env.StorePassword(settings.PasswordName, string(password)); err != nil {
		return err
	}

	cmd.Printf("Stored in the keyring as %q.\n", settings.PasswordName)

	return nil
}

func deletePassword(cmd *cobra.Command, env *Env) error {
	settings, err := keyringSettings(env)
	if err != nil {
		return err
	}

	if err := env.DeletePassword(settings.PasswordName); err != nil {
		return err
	}

	cmd.Printf("Removed %q from the keyring.\n", settings.PasswordName)

	return nil
}

func keyringSettings(env *Env) (config.Settings, error) {
	settings, err := config.Inspect(env.System)
	if err != nil {
		return config.Settings{}, err
	}

	if settings.PasswordSource != config.SourceKeyring {
		return config.Settings{}, ErrOtherSource
	}

	return settings, nil
}

// verifyPassword asks sudo once. A wrong password in the keyring would otherwise fail again with
// every command, and several failures can lock the account.
func verifyPassword(ctx context.Context, env *Env, sudoPath string, password []byte) error {
	if len(password) == 0 {
		return ErrEmptyPassword
	}

	verifyCtx, cancel := context.WithTimeout(ctx, verifyTimeout)
	defer cancel()

	line := append(bytes.Clone(password), '\n')
	defer config.ZeroBytes(line)

	proc := env.Runner.Run(verifyCtx, &executor.ProcessSpec{
		Path:   sudoPath,
		Args:   []string{"-k", "-S", "-p", "", "-v"},
		Env:    executor.SanitizedEnv(os.Environ(), ""),
		Stdin:  bytes.NewReader(line),
		Stdout: io.Discard,
		Stderr: io.Discard,
	})
	if proc.Err != nil {
		return ErrPasswordRefused
	}

	return nil
}

// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package cli defines the command line of SudoMCP.
package cli

import (
	"context"
	"errors"
	"io"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/keyring"
	"github.com/leitwolf11/sudomcp/internal/version"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrNoCommand indicates that sudomcp was started without saying what to do.
	ErrNoCommand sentinelError = "no command given; to start the server: sudomcp serve"

	exitOK  = 0
	exitErr = 1
)

// Env holds what the commands use of the outside world.
type Env struct {
	Stdout         io.Writer
	Stderr         io.Writer
	Transport      mcp.Transport
	Runner         executor.Runner
	ReadPassword   func(ctx context.Context, prompt string) ([]byte, error)
	StorePassword  func(name, password string) error
	DeletePassword func(name string) error
	System         config.System
}

// DefaultEnv returns the real terminal, keyring, sudo and standard streams.
func DefaultEnv() *Env {
	return &Env{
		Stdout:         os.Stdout,
		Stderr:         os.Stderr,
		Transport:      &mcp.StdioTransport{},
		Runner:         executor.OSRunner{},
		ReadPassword:   readFromTerminal,
		StorePassword:  keyring.Set,
		DeletePassword: keyring.Delete,
		System:         config.DefaultSystem(),
	}
}

// Run executes the command line and returns the exit code.
func Run(ctx context.Context, env *Env, args []string) int {
	root := newRootCommand(env) //nolint:contextcheck // Commands get ctx from Cobra.
	root.SetArgs(args)
	root.SetOut(env.Stdout)
	root.SetErr(env.Stderr)

	if err := root.ExecuteContext(ctx); err != nil {
		if !errors.Is(err, errReported) {
			root.PrintErrln("sudomcp:", err)
		}

		return exitErr
	}

	return exitOK
}

func newRootCommand(env *Env) *cobra.Command {
	root := &cobra.Command{
		Use:   "sudomcp",
		Short: "Lets AI agents run commands through sudo after your approval",
		Long: "SudoMCP is an MCP server for Linux. It runs commands through sudo after you\n" +
			"approved each of them in your MCP client.",
		Version:       version.Current().Version,
		Args:          cobra.NoArgs,
		SilenceErrors: true,
		SilenceUsage:  true,
		// Standard output belongs to MCP in a client that starts sudomcp without a command.
		RunE: func(cmd *cobra.Command, _ []string) error {
			cmd.PrintErrln(cmd.UsageString())

			return ErrNoCommand
		},
	}
	root.AddCommand(newServeCommand(env), newPasswordCommand(env))

	return root
}

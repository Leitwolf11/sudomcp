// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli

import (
	"context"
	"log/slog"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/server"
)

const (
	envLogLevel = "SUDOMCP_LOG_LEVEL"

	// errReported marks an error that the log already has.
	errReported sentinelError = "already reported"
)

func newServeCommand(env *Env) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Run the MCP server on standard input and output",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			return serve(cmd.Context(), env)
		},
	}
}

func serve(parent context.Context, env *Env) error {
	logger := logging.New(env.Stderr, resolveLogLevel(env.System.LookupEnv))

	ctx, stop := signal.NotifyContext(parent, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv, err := server.New(&server.Options{
		Logger:   logger,
		System:   env.System,
		Executor: executor.New(executor.Options{Runner: env.Runner}),
	})
	if err != nil {
		return report(ctx, logger, "server initialization failed", err)
	}

	if err := srv.Run(ctx, env.Transport); err != nil {
		return report(ctx, logger, "server stopped with error", err)
	}

	return nil
}

func report(ctx context.Context, logger *slog.Logger, message string, err error) error {
	logger.ErrorContext(ctx, message, slog.String("error", logging.SanitizeError(err)))

	return errReported
}

func resolveLogLevel(lookupEnv func(string) (string, bool)) slog.Level {
	raw, found := lookupEnv(envLogLevel)
	if !found {
		return slog.LevelInfo
	}

	level, err := logging.ParseLevel(raw)
	if err != nil {
		return slog.LevelInfo
	}

	return level
}

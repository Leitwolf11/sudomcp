// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package server implements the SudoMCP stdio MCP server and tool handlers.
package server

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
	"github.com/leitwolf11/sudomcp/internal/authorization"
	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
	"github.com/leitwolf11/sudomcp/internal/logging"
	"github.com/leitwolf11/sudomcp/internal/version"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrRootExecutionForbidden indicates that SudoMCP refused to start as root.
	ErrRootExecutionForbidden sentinelError = "sudomcp must not run as root"
	// ErrServerFailed indicates that the MCP server exited with an error.
	ErrServerFailed sentinelError = "mcp server failed"

	// ServerName is the canonical MCP server name.
	ServerName = "sudomcp"

	toolSudoExec = "sudo_exec"
	toolSudoInfo = "sudo_info"
	rootEUID     = 0
)

// Options configures SudoMCP server dependencies for production and testing.
type Options struct {
	Policy                    authorization.Policy
	Logger                    *slog.Logger
	Executor                  *executor.Executor
	System                    config.System
	Version                   version.Info
	SupportedProtocolVersions []string
	Approver                  approval.Approver
}

// Server wraps the official MCP SDK server and SudoMCP security boundaries.
type Server struct {
	policy     authorization.Policy
	mcpServer  *mcp.Server
	logger     *slog.Logger
	exec       *executor.Executor
	challenges *approval.ChallengeStore
	sys        config.System
	version    version.Info
	approver   approval.Approver
}

// New validates non-root execution and creates a configured SudoMCP server.
func New(opts *Options) (*Server, error) {
	resolved := fillDefaults(opts)
	if resolved.System.GetEUID() == rootEUID {
		return nil, ErrRootExecutionForbidden
	}

	srv := buildServer(resolved)
	srv.registerTools()

	return srv, nil
}

// MCPServer exposes the underlying official MCP server for transport integration.
func (s *Server) MCPServer() *mcp.Server {
	return s.mcpServer
}

// Run serves MCP requests over transport until the client disconnects or ctx is canceled.
func (s *Server) Run(ctx context.Context, transport mcp.Transport) error {
	if transport == nil {
		transport = &mcp.StdioTransport{}
	}

	s.logger.InfoContext(ctx, "starting sudomcp server",
		slog.String("version", s.version.Version),
		slog.String("os", s.version.GOOS),
		slog.String("arch", s.version.GOARCH),
	)

	if err := s.mcpServer.Run(ctx, transport); err != nil {
		return fmt.Errorf("%w: %w", ErrServerFailed, err)
	}

	return nil
}

func fillDefaults(opts *Options) *Options {
	resolved := &Options{}
	if opts != nil {
		*resolved = *opts
	}

	applyCoreDefaults(resolved)

	return resolved
}

func applyCoreDefaults(opts *Options) {
	if opts.Logger == nil {
		opts.Logger = logging.New(os.Stderr, slog.LevelInfo)
	}

	if opts.System.GetEUID == nil {
		opts.System = config.DefaultSystem()
	}

	if opts.Executor == nil {
		opts.Executor = executor.New(executor.Options{})
	}

	if opts.Version.Version == "" {
		opts.Version = version.Current()
	}

	opts.Approver = approval.NewApprover(opts.Approver.Timeout())
	opts.Policy = authorization.NewPolicy()
}

func buildServer(opts *Options) *Server {
	return &Server{
		mcpServer:  newMCPServer(opts),
		logger:     opts.Logger,
		exec:       opts.Executor,
		challenges: approval.NewChallengeStore(opts.Approver.Timeout(), nil),
		sys:        opts.System,
		version:    opts.Version,
		approver:   opts.Approver,
		policy:     opts.Policy,
	}
}

func newMCPServer(opts *Options) *mcp.Server {
	impl := &mcp.Implementation{Name: ServerName, Version: opts.Version.Version}

	return mcp.NewServer(impl, &mcp.ServerOptions{
		Logger:                    opts.Logger,
		SupportedProtocolVersions: opts.SupportedProtocolVersions,
		Instructions: "SudoMCP executes privileged Linux commands through sudo only after " +
			"explicit per-operation user approval via MCP Elicitation Form Mode.",
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
}

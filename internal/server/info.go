// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server

import (
	"context"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/logging"
)

// InfoInput defines the MCP tool input schema for sudo_info.
type InfoInput struct{}

// InfoOutput defines the structured response for sudo_info without exposing secrets.
type InfoOutput struct {
	Version              string   `json:"version"`
	OS                   string   `json:"os"`
	Arch                 string   `json:"arch"`
	PasswordSource       string   `json:"password_source"`
	Capabilities         []string `json:"capabilities"`
	ElicitationSupported bool     `json:"elicitation_supported"`
	SudoAvailable        bool     `json:"sudo_available"`
	ConfigValid          bool     `json:"config_valid"`
	ConfigFileFound      bool     `json:"config_file_found"`
}

func (s *Server) registerTools() {
	execTool := buildTool(
		toolSudoExec,
		"Execute Privileged Command",
		"Execute an authorized privileged Linux command through sudo after explicit user approval.",
		false,
	)
	infoTool := buildTool(
		toolSudoInfo,
		"SudoMCP Server Information",
		"Return SudoMCP version, platform, capability, sudo, and configuration status.",
		true,
	)

	mcp.AddTool(s.mcpServer, execTool, s.handleSudoExec)
	mcp.AddTool(s.mcpServer, infoTool, s.handleSudoInfo)
}

func buildTool(name, title, description string, readOnly bool) *mcp.Tool {
	destructive := !readOnly
	openWorld := !readOnly

	return &mcp.Tool{
		Name:        name,
		Description: description,
		Annotations: &mcp.ToolAnnotations{
			Title:           title,
			ReadOnlyHint:    readOnly,
			DestructiveHint: &destructive,
			IdempotentHint:  readOnly,
			OpenWorldHint:   &openWorld,
		},
	}
}

func (s *Server) handleSudoInfo(
	ctx context.Context,
	req *mcp.CallToolRequest,
	_ InfoInput,
) (*mcp.CallToolResult, InfoOutput, error) {
	opID := logging.NewOperationID()
	status := config.Check(s.sys)
	output := s.buildInfoOutput(req, status)

	s.logInfoRequest(ctx, opID, status)

	return nil, output, nil
}

func (s *Server) buildInfoOutput(req *mcp.CallToolRequest, status config.Status) InfoOutput {
	return InfoOutput{
		Version:              s.version.Version,
		OS:                   s.version.GOOS,
		Arch:                 s.version.GOARCH,
		Capabilities:         []string{"tools", "elicitation_form_required"},
		ElicitationSupported: newSessionElicitor(req).SupportsFormElicitation(),
		SudoAvailable:        status.SudoAvailable,
		ConfigValid:          status.ConfigValid,
		ConfigFileFound:      status.ConfigFileFound,
		PasswordSource:       string(status.PasswordSource),
	}
}

func (s *Server) logInfoRequest(ctx context.Context, opID string, status config.Status) {
	s.logger.InfoContext(ctx, "handled tool request",
		slog.String("operation_id", opID),
		slog.String("tool", toolSudoInfo),
		slog.Bool("config_valid", status.ConfigValid),
		slog.Bool("sudo_available", status.SudoAvailable),
	)
}

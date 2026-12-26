// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package approval

import (
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const baseLines = 7

// BuildParams constructs the MCP Elicitation Form Mode parameters for req.
func BuildParams(req *Request) *mcp.ElicitParams {
	return &mcp.ElicitParams{
		Mode:            elicitModeForm,
		Message:         formatApprovalMessage(req),
		RequestedSchema: approvalSchema(),
	}
}

func formatApprovalMessage(req *Request) string {
	privilege := req.PrivilegeLevel
	if privilege == "" {
		privilege = defaultPrivDesc
	}

	lines := make([]string, 0, len(req.Warnings)+baseLines)
	for _, warning := range req.Warnings {
		lines = append(lines, "WARNING: "+warning)
	}

	lines = append(lines,
		"SudoMCP privileged execution approval request",
		"Operation: sudo_exec",
		"Operation ID: "+req.OperationID,
		"Executable: "+strconv.Quote(req.Command),
		"Arguments: "+formatArgs(req.Args),
		"Privilege level: "+privilege,
		"Security implications: This command will run with elevated privileges without a "+
			"sandbox. Changes may modify system state and cannot be automatically undone.",
	)

	return strings.Join(lines, "\n")
}

func formatArgs(args []string) string {
	if len(args) == 0 {
		return "(none)"
	}

	quoted := make([]string, len(args))
	for i, arg := range args {
		quoted[i] = strconv.Quote(arg)
	}

	return "[" + strings.Join(quoted, ", ") + "]"
}

func approvalSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			fieldApproved: map[string]any{
				"type":  "boolean",
				"title": "Approve privileged command execution",
				"description": "Select true to explicitly approve running this exact command " +
					"with elevated privileges.",
			},
		},
		"required": []string{fieldApproved},
	}
}

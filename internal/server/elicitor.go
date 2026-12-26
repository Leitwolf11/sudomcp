// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/approval"
)

type sessionElicitor struct {
	session *mcp.ServerSession
	caps    *mcp.ClientCapabilities
}

func newSessionElicitor(req *mcp.CallToolRequest) sessionElicitor {
	if req == nil {
		return sessionElicitor{}
	}

	return sessionElicitor{
		session: req.Session,
		caps:    req.ClientCapabilities(),
	}
}

func (s sessionElicitor) SupportsFormElicitation() bool {
	return s.session != nil && supportsFormElicitation(s.caps)
}

func (s sessionElicitor) Elicit(
	ctx context.Context,
	params *mcp.ElicitParams,
) (*mcp.ElicitResult, error) {
	if s.session == nil {
		return nil, approval.ErrElicitationUnsupported
	}

	res, err := s.session.Elicit(ctx, params)
	if err != nil {
		return nil, fmt.Errorf("elicitation request failed: %w", err)
	}

	return res, nil
}

func supportsFormElicitation(caps *mcp.ClientCapabilities) bool {
	if caps == nil || caps.Elicitation == nil {
		return false
	}

	if caps.Elicitation.Form != nil {
		return true
	}

	return caps.Elicitation.URL == nil
}

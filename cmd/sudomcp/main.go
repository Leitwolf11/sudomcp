// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Command sudomcp runs the SudoMCP Model Context Protocol server and manages its password.
package main

import (
	"context"
	"os"

	"github.com/leitwolf11/sudomcp/internal/cli"
)

func main() {
	os.Exit(cli.Run(context.Background(), cli.DefaultEnv(), os.Args[1:]))
}

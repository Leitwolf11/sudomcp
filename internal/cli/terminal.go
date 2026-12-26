// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"golang.org/x/term"
)

const (
	// ErrNoTerminal indicates that there is no terminal to type the password in.
	ErrNoTerminal sentinelError = "the password can only be typed in a terminal"
	// ErrInterrupted indicates that the user gave up at the prompt.
	ErrInterrupted sentinelError = "interrupted; nothing was stored"

	terminalPath = "/dev/tty"
)

type typed struct {
	err      error
	password []byte
}

// readFromTerminal reads a line without showing it. It opens the terminal itself, so that nothing
// can be piped in.
func readFromTerminal(ctx context.Context, prompt string) ([]byte, error) {
	tty, err := os.OpenFile(terminalPath, os.O_RDWR, 0)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoTerminal, err)
	}
	defer closeQuietly(tty)

	return readHidden(ctx, tty, prompt)
}

func readHidden(ctx context.Context, tty *os.File, prompt string) ([]byte, error) {
	descriptor := int(tty.Fd())

	state, err := term.GetState(descriptor)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoTerminal, err)
	}

	if _, err = tty.WriteString(prompt); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrNoTerminal, err)
	}

	password, err := awaitPassword(ctx, descriptor)
	restoreTerminal(tty, descriptor, state)

	return password, err
}

// awaitPassword returns on Ctrl+C too, so that the terminal can be put right again.
func awaitPassword(ctx context.Context, descriptor int) ([]byte, error) {
	signalCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	lines := make(chan typed, 1)

	go func() {
		password, err := term.ReadPassword(descriptor)
		lines <- typed{password: password, err: err}
	}()

	select {
	case line := <-lines:
		if line.err != nil {
			return nil, fmt.Errorf("%w: %w", ErrNoTerminal, line.err)
		}

		return line.password, nil
	case <-signalCtx.Done():
		return nil, ErrInterrupted
	}
}

func restoreTerminal(tty io.Writer, descriptor int, state *term.State) {
	if err := term.Restore(descriptor, state); err != nil {
		return
	}

	if _, err := io.WriteString(tty, "\n"); err != nil {
		return
	}
}

func closeQuietly(closer io.Closer) {
	if err := closer.Close(); err != nil {
		return
	}
}

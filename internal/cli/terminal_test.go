// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli_test

import (
	"context"
	"errors"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/sys/unix"
	"golang.org/x/term"

	"github.com/leitwolf11/sudomcp/internal/cli"
)

const (
	testPrompt = "Password: "
	patience   = 5 * time.Second
)

func TestPasswordIsReadWithoutEcho(t *testing.T) {
	t.Parallel()

	pty := openTerminal(t)
	keyboard, tty := pty.keyboard, pty.tty
	before := terminalState(t, tty)

	go typeAfterPrompt(t, keyboard, testPassword+"\n")

	got, err := cli.ReadHidden(t.Context(), tty, testPrompt)
	if err != nil || string(got) != testPassword {
		t.Fatalf("read failed: %v", err)
	}

	if screen := readScreen(t, keyboard); strings.Contains(screen, testPassword) {
		t.Fatalf("the password was shown: %q", screen)
	}

	if terminalState(t, tty) != before {
		t.Fatal("the terminal was not restored")
	}
}

func TestInterruptedPromptRestoresTheTerminal(t *testing.T) {
	t.Parallel()

	tty := openTerminal(t).tty
	before := terminalState(t, tty)

	ctx, cancel := context.WithTimeout(t.Context(), patience/50)
	defer cancel()

	if _, err := cli.ReadHidden(ctx, tty, testPrompt); !errors.Is(err, cli.ErrInterrupted) {
		t.Fatalf("got %v, want ErrInterrupted", err)
	}

	if terminalState(t, tty) != before {
		t.Fatal("the terminal was not restored")
	}
}

func TestPromptNeedsATerminal(t *testing.T) {
	t.Parallel()

	file, err := os.CreateTemp(t.TempDir(), "plain")
	if err != nil {
		t.Fatal(err)
	}

	closeAtEnd(t, file)

	if _, err := cli.ReadHidden(t.Context(), file, testPrompt); !errors.Is(err, cli.ErrNoTerminal) {
		t.Fatalf("got %v, want ErrNoTerminal", err)
	}
}

func closeAtEnd(t *testing.T, file *os.File) {
	t.Helper()

	t.Cleanup(func() {
		if err := file.Close(); err != nil {
			t.Errorf("close: %v", err)
		}
	})
}

type terminal struct {
	keyboard *os.File
	tty      *os.File
}

// openTerminal returns both ends of a new pseudo-terminal.
func openTerminal(t *testing.T) terminal {
	t.Helper()

	keyboard, err := os.OpenFile("/dev/ptmx", os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Skipf("no pseudo-terminals here: %v", err)
	}

	closeAtEnd(t, keyboard)

	descriptor := int(keyboard.Fd())
	if err = unix.IoctlSetPointerInt(descriptor, unix.TIOCSPTLCK, 0); err != nil {
		t.Fatal(err)
	}

	number, err := unix.IoctlGetInt(descriptor, unix.TIOCGPTN)
	if err != nil {
		t.Fatal(err)
	}

	tty, err := os.OpenFile("/dev/pts/"+strconv.Itoa(number), os.O_RDWR|unix.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}

	closeAtEnd(t, tty)

	return terminal{keyboard: keyboard, tty: tty}
}

// typeAfterPrompt waits until the echo is off, as a person does by reading the prompt.
func typeAfterPrompt(t *testing.T, keyboard *os.File, line string) {
	t.Helper()

	descriptor := int(keyboard.Fd())

	for range 500 {
		state, err := unix.IoctlGetTermios(descriptor, unix.TCGETS)
		if err != nil || state.Lflag&unix.ECHO == 0 {
			break
		}

		time.Sleep(patience / 500)
	}

	if _, err := keyboard.WriteString(line); err != nil {
		t.Errorf("type: %v", err)
	}
}

func readScreen(t *testing.T, keyboard *os.File) string {
	t.Helper()

	screen := make([]byte, 256)

	count, err := keyboard.Read(screen)
	if err != nil {
		t.Fatal(err)
	}

	return string(screen[:count])
}

func terminalState(t *testing.T, tty *os.File) term.State {
	t.Helper()

	state, err := term.GetState(int(tty.Fd()))
	if err != nil {
		t.Fatal(err)
	}

	return *state
}

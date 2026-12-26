// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli_test

import (
	"bytes"
	"context"
	"io"
	"io/fs"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/cli"
	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
)

const (
	errFake      = testError("simulated failure")
	testPassword = "placeholder-pw"
	cmdServe     = "serve"
	testUID      = 1000
)

type testError string

func (e testError) Error() string {
	return string(e)
}

type fixture struct {
	stored map[string]string
	env    *cli.Env
	stdin  string
	args   []string
	stdout bytes.Buffer
	stderr bytes.Buffer
}

func newFixture(payload string, sudoErr error) *fixture {
	fix := &fixture{stored: map[string]string{}}
	fix.env = &cli.Env{
		Stdout: &fix.stdout,
		Stderr: &fix.stderr,
		System: fakeSystem(payload),
		Runner: runnerFunc(func(spec *executor.ProcessSpec) executor.ProcessResult {
			fix.args = spec.Args
			fix.stdin = readAll(spec.Stdin)

			return executor.ProcessResult{Err: sudoErr}
		}),
		ReadPassword: func(context.Context, string) ([]byte, error) {
			return []byte(testPassword), nil
		},
		StorePassword: func(name, password string) error {
			fix.stored[name] = password

			return nil
		},
		DeletePassword: func(name string) error {
			delete(fix.stored, name)

			return nil
		},
	}

	return fix
}

func (f *fixture) run(t *testing.T, args ...string) int {
	t.Helper()

	return cli.Run(t.Context(), f.env, args)
}

func TestPasswordSetChecksAndStores(t *testing.T) {
	t.Parallel()

	fix := newFixture("", nil)
	if code := fix.run(t, "password", "set"); code != 0 {
		t.Fatalf("exit %d: %s", code, fix.stderr.String())
	}

	if fix.stored["sudomcp"] != testPassword || fix.stdin != testPassword+"\n" {
		t.Fatal("the password was not checked and stored")
	}

	shown := fix.stdout.String() + fix.stderr.String() + strings.Join(fix.args, " ")
	if strings.Contains(shown, testPassword) {
		t.Fatalf("the password was shown: %s", shown)
	}

	if code := fix.run(t, "password", "delete"); code != 0 || len(fix.stored) != 0 {
		t.Fatalf("exit %d, stored %d", code, len(fix.stored))
	}
}

func TestPasswordSetStoresNothingOnFailure(t *testing.T) {
	t.Parallel()

	refused := newFixture("", errFake)
	otherSource := newFixture(`{"password":"Environment(X)"}`, nil)
	broken := newFixture(`{`, nil)
	empty := newFixture("", nil)
	empty.env.ReadPassword = func(context.Context, string) ([]byte, error) { return nil, nil }
	noTerminal := newFixture("", nil)
	noTerminal.env.ReadPassword = func(context.Context, string) ([]byte, error) {
		return nil, cli.ErrNoTerminal
	}

	for name, fix := range map[string]*fixture{
		"refused": refused, "other source": otherSource, "broken": broken, "empty": empty,
		"no terminal": noTerminal,
	} {
		if code := fix.run(t, "password", "set"); code == 0 || len(fix.stored) != 0 {
			t.Errorf("%s: exit %d, stored %d", name, code, len(fix.stored))
		}

		if fix.stderr.Len() == 0 {
			t.Errorf("%s: no explanation", name)
		}
	}
}

func TestKeyringFailuresAreReported(t *testing.T) {
	t.Parallel()

	fix := newFixture("", nil)
	fix.env.StorePassword = func(string, string) error { return errFake }
	fix.env.DeletePassword = func(string) error { return errFake }

	if fix.run(t, "password", "set") == 0 || fix.run(t, "password", "delete") == 0 {
		t.Fatal("a failure of the keyring was hidden")
	}
}

// A client that still starts sudomcp without a command must not read help as MCP messages.
func TestBareCommandLeavesStandardOutputAlone(t *testing.T) {
	t.Parallel()

	fix := newFixture("", nil)
	if code := fix.run(t); code == 0 || fix.stdout.Len() != 0 {
		t.Fatalf("exit %d, stdout %q", code, fix.stdout.String())
	}

	if !strings.Contains(fix.stderr.String(), "sudomcp serve") {
		t.Fatalf("no hint: %s", fix.stderr.String())
	}

	if code := fix.run(t, "--version"); code != 0 || fix.stdout.Len() == 0 {
		t.Fatalf("--version: exit %d", code)
	}
}

func TestServeUntilTheClientLeaves(t *testing.T) {
	t.Parallel()

	fix := newFixture("", nil)
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	fix.env.Transport = serverTransport

	done := make(chan int, 1)
	go func() { done <- cli.Run(t.Context(), fix.env, []string{cmdServe}) }()

	client := mcp.NewClient(&mcp.Implementation{Name: "cli-test", Version: "1.0.0"}, nil)

	session, err := client.Connect(t.Context(), clientTransport, nil)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}

	if err := session.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}

	if code := <-done; code != 0 || fix.stdout.Len() != 0 {
		t.Fatalf("exit %d, stdout %q", code, fix.stdout.String())
	}
}

func TestServeUsesTheLogLevel(t *testing.T) {
	t.Parallel()

	for level, wantStart := range map[string]bool{"INFO": true, "ERROR": false, "nonsense": true} {
		fix := newFixture("", nil)
		fix.env.System.LookupEnv = func(key string) (string, bool) {
			return level, key == "SUDOMCP_LOG_LEVEL"
		}
		_, fix.env.Transport = mcp.NewInMemoryTransports()

		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		cli.Run(ctx, fix.env, []string{cmdServe})

		if got := strings.Contains(fix.stderr.String(), "starting"); got != wantStart {
			t.Errorf("%s: start logged = %v", level, got)
		}
	}
}

func TestDefaultEnvIsComplete(t *testing.T) {
	t.Parallel()

	env := cli.DefaultEnv()
	if env.Transport == nil || env.Runner == nil || env.ReadPassword == nil ||
		env.StorePassword == nil || env.DeletePassword == nil || env.System.ReadKeyring == nil {
		t.Fatalf("incomplete: %+v", env)
	}
}

func TestServeRefusesRootAndReportsFailure(t *testing.T) {
	t.Parallel()

	root := newFixture("", nil)
	root.env.System.GetEUID = func() int { return 0 }

	if root.run(t, cmdServe) == 0 {
		t.Fatal("started as root")
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	stopped := newFixture("", nil)
	_, stopped.env.Transport = mcp.NewInMemoryTransports()

	if cli.Run(ctx, stopped.env, []string{cmdServe}) == 0 {
		t.Fatal("a failed server exited with 0")
	}
}

type runnerFunc func(*executor.ProcessSpec) executor.ProcessResult

func (f runnerFunc) Run(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	return f(spec)
}

func readAll(reader io.Reader) string {
	data, err := io.ReadAll(reader)
	if err != nil {
		return ""
	}

	return string(data)
}

// fakeSystem has no config.json when payload is empty.
func fakeSystem(payload string) config.System {
	return config.System{
		LookupEnv:    func(key string) (string, bool) { return "/home/alice", key == "HOME" },
		LookPath:     func(string) (string, error) { return "/usr/bin/sudo", nil },
		GetEUID:      func() int { return testUID },
		EvalSymlinks: func(path string) (string, error) { return path, nil },
		Lstat: func(string) (config.FileMeta, error) {
			return config.FileMeta{Mode: fs.ModeDir | config.RequiredDirPerm, UID: testUID}, nil
		},
		Stat: func(string) (config.FileMeta, error) {
			return config.FileMeta{Mode: 0o4755, UID: 0}, nil
		},
		OpenNoFollow: func(string) (config.OpenedFile, error) {
			if payload == "" {
				return config.OpenedFile{}, fs.ErrNotExist
			}

			return config.OpenedFile{
				Reader: io.NopCloser(strings.NewReader(payload)),
				Meta:   config.FileMeta{Mode: config.RequiredFilePerm, UID: testUID},
			}, nil
		},
	}
}

// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package server_test

import (
	"context"
	"io"
	"io/fs"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/leitwolf11/sudomcp/internal/config"
	"github.com/leitwolf11/sudomcp/internal/executor"
)

type syncBuffer struct {
	data []byte
	mu   sync.Mutex
}

func (b *syncBuffer) Write(chunk []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	b.data = append(b.data, chunk...)

	return len(chunk), nil
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()

	return string(b.data)
}

type runnerFunc func(context.Context, *executor.ProcessSpec) executor.ProcessResult

func (f runnerFunc) Run(ctx context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	return f(ctx, spec)
}

func fakeSystem(openCount *atomic.Int32) config.System {
	return config.System{
		LookupEnv:    func(key string) (string, bool) { return "/home/alice", key == "HOME" },
		LookPath:     func(string) (string, error) { return "/usr/bin/sudo", nil },
		GetEUID:      func() int { return testUserUID },
		EvalSymlinks: func(path string) (string, error) { return path, nil },
		Lstat:        fakeDirMeta,
		Stat:         fakeSudoMeta,
		OpenNoFollow: fakeOpenConfig(openCount),
	}
}

func fakeDirMeta(string) (config.FileMeta, error) {
	return config.FileMeta{Mode: fs.ModeDir | config.RequiredDirPerm, UID: testUserUID}, nil
}

func fakeSudoMeta(string) (config.FileMeta, error) {
	return config.FileMeta{Mode: 0o4755, UID: 0}, nil
}

func fakeOpenConfig(openCount *atomic.Int32) func(string) (config.OpenedFile, error) {
	payload := `{"password":"placeholder-secret","sudo":"/usr/bin/sudo"}`

	return func(string) (config.OpenedFile, error) {
		if openCount != nil {
			openCount.Add(1)
		}

		return config.OpenedFile{
			Reader: io.NopCloser(strings.NewReader(payload)),
			Meta: config.FileMeta{
				Mode: config.RequiredFilePerm,
				UID:  testUserUID,
				Size: int64(len(payload)),
			},
		}, nil
	}
}

func fakeExecHandler(_ context.Context, spec *executor.ProcessSpec) executor.ProcessResult {
	if slices.Contains(spec.Args, "--") {
		if _, err := io.WriteString(spec.Stdout, "6.12.0-linux\n"); err != nil {
			return executor.ProcessResult{Err: err, ExitCode: 1}
		}
	}

	return executor.ProcessResult{ExitCode: 0}
}

func approveHandler(
	approve bool,
) func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
	return func(_ context.Context, _ *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
		if !approve {
			return &mcp.ElicitResult{Action: "decline"}, nil
		}

		return &mcp.ElicitResult{
			Action:  actionAccept,
			Content: map[string]any{"approved": true},
		}, nil
	}
}

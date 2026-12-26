// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package version_test

import (
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/leitwolf11/sudomcp/internal/version"
)

const unknownVal = "unknown"

func TestCurrent(t *testing.T) {
	t.Parallel()

	info := version.Current()
	if info.GOOS != runtime.GOOS || info.GOARCH != runtime.GOARCH {
		t.Fatalf("unexpected platform: %+v", info)
	}

	if info.Version == "" {
		t.Fatal("expected non-empty version")
	}
}

func TestFromBuildInfoMissing(t *testing.T) {
	t.Parallel()

	info := version.FromBuildInfo(nil, false)
	assertVersionInfo(t, &info, &version.Info{
		Version:   "v0.1.0",
		Commit:    unknownVal,
		BuildTime: unknownVal,
	})
}

func TestFromBuildInfoPopulated(t *testing.T) {
	t.Parallel()

	bi := &debug.BuildInfo{
		Main: debug.Module{Version: "v1.2.3"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: "abc123"},
			{Key: "vcs.time", Value: "2026-12-26T00:00:00Z"},
			{Key: "vcs.modified", Value: "false"},
		},
	}

	info := version.FromBuildInfo(bi, true)
	assertVersionInfo(t, &info, &version.Info{
		Version:   "v1.2.3",
		Commit:    "abc123",
		BuildTime: "2026-12-26T00:00:00Z",
	})
}

func TestFromBuildInfoDevelAndEmptySettings(t *testing.T) {
	t.Parallel()

	bi := &debug.BuildInfo{
		Main: debug.Module{Version: "(devel)"},
		Settings: []debug.BuildSetting{
			{Key: "vcs.revision", Value: ""},
			{Key: "vcs.time", Value: ""},
		},
	}

	info := version.FromBuildInfo(bi, true)
	assertVersionInfo(t, &info, &version.Info{
		Version:   "v0.1.0",
		Commit:    unknownVal,
		BuildTime: unknownVal,
	})
}

func assertVersionInfo(t *testing.T, got, want *version.Info) {
	t.Helper()

	if got.Version != want.Version || got.Commit != want.Commit || got.BuildTime != want.BuildTime {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}

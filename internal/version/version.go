// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package version reports SudoMCP build and runtime metadata.
package version

import (
	"runtime"
	"runtime/debug"
)

const (
	defaultVersion = "v0.1.0"
	unknownValue   = "unknown"
)

// Info describes build and platform metadata for SudoMCP.
type Info struct {
	Version   string
	Commit    string
	BuildTime string
	GOOS      string
	GOARCH    string
}

// Current returns build and runtime metadata for the running binary.
func Current() Info {
	bi, ok := debug.ReadBuildInfo()

	return FromBuildInfo(bi, ok)
}

// FromBuildInfo extracts version metadata from Go build information.
func FromBuildInfo(bi *debug.BuildInfo, ok bool) Info {
	info := Info{
		Version:   defaultVersion,
		Commit:    unknownValue,
		BuildTime: unknownValue,
		GOOS:      runtime.GOOS,
		GOARCH:    runtime.GOARCH,
	}

	if !ok || bi == nil {
		return info
	}

	applyMainVersion(&info, bi.Main.Version)
	applyBuildSettings(&info, bi.Settings)

	return info
}

func applyMainVersion(info *Info, mainVersion string) {
	if mainVersion != "" && mainVersion != "(devel)" {
		info.Version = mainVersion
	}
}

func applyBuildSettings(info *Info, settings []debug.BuildSetting) {
	for _, setting := range settings {
		applyBuildSetting(info, setting)
	}
}

func applyBuildSetting(info *Info, setting debug.BuildSetting) {
	switch setting.Key {
	case "vcs.revision":
		setIfNonEmpty(&info.Commit, setting.Value)
	case "vcs.time":
		setIfNonEmpty(&info.BuildTime, setting.Value)
	default:
		return
	}
}

func setIfNonEmpty(target *string, value string) {
	if value != "" {
		*target = value
	}
}

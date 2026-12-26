// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package config

import (
	"errors"
	"fmt"
	"io/fs"
	"time"
)

type validatedRaw struct {
	configPath string
	sudoPath   string
	password   passwordSpec
	timeout    time.Duration
	fileFound  bool
}

func loadValidatedRaw(sys System) (validatedRaw, error) {
	cfgPath, err := ResolvePath(sys.LookupEnv)
	if err != nil {
		return validatedRaw{}, err
	}

	raw, found, err := readRawConfig(cfgPath, sys)
	if err != nil {
		return validatedRaw{}, err
	}

	settings, err := validateRaw(raw, sys)
	settings.configPath = cfgPath
	settings.fileFound = found

	return settings, err
}

// readRawConfig returns the defaults when there is no config.json. A file that is there but cannot
// be read or trusted is an error, never a reason to fall back.
func readRawConfig(cfgPath string, sys System) (RawConfig, bool, error) {
	data, err := readSecureConfigFile(cfgPath, sys)
	if errors.Is(err, fs.ErrNotExist) {
		return RawConfig{Password: DefaultPassword}, false, nil
	}

	if err != nil {
		return RawConfig{}, false, err
	}

	raw, err := ParseJSON(data)

	return raw, true, err
}

func validateRaw(raw RawConfig, sys System) (validatedRaw, error) {
	spec, err := parsePasswordSpec(raw.Password)
	if err != nil {
		return validatedRaw{}, err
	}

	timeout, err := parseTimeout(raw.Timeout)
	if err != nil {
		return validatedRaw{}, err
	}

	sudoPath, err := ResolveSudoPath(raw.Sudo, sys)
	if err != nil {
		return validatedRaw{}, err
	}

	return validatedRaw{sudoPath: sudoPath, password: spec, timeout: timeout}, nil
}

// parseTimeout reads a duration such as "45m". Empty means the default of the executor.
func parseTimeout(raw string) (time.Duration, error) {
	if raw == "" {
		return 0, nil
	}

	timeout, err := time.ParseDuration(raw)
	if err != nil || timeout < MinTimeout || timeout > MaxTimeout {
		return 0, fmt.Errorf(
			"%w: timeout must be a duration from %s to %s, such as \"45m\"",
			ErrInvalidConfig, MinTimeout, MaxTimeout,
		)
	}

	return timeout, nil
}

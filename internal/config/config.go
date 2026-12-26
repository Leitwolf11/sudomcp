// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

// Package config loads and validates SudoMCP XDG configuration files securely.
package config

import (
	"fmt"
	"io/fs"
	"path/filepath"
	"time"
)

type sentinelError string

func (e sentinelError) Error() string {
	return string(e)
}

const (
	// ErrInvalidConfig indicates malformed or invalid configuration content.
	ErrInvalidConfig sentinelError = "invalid configuration"
	// ErrInvalidPassword indicates an invalid or unresolvable password setting.
	ErrInvalidPassword sentinelError = "invalid password configuration"
	// ErrInvalidSudo indicates an invalid or untrusted sudo executable.
	ErrInvalidSudo sentinelError = "invalid sudo executable"
	// ErrUnsafePath indicates an unsafe directory, file permission, ownership, or symlink.
	ErrUnsafePath sentinelError = "unsafe configuration path"
	// ErrConfigIO indicates an input/output error reading configuration files.
	ErrConfigIO sentinelError = "configuration read failure"

	// RequiredDirPerm is the exact permission mode required on the config directory.
	RequiredDirPerm fs.FileMode = 0o700
	// RequiredFilePerm is the exact permission mode required on config.json.
	RequiredFilePerm fs.FileMode = 0o600

	// DefaultPassword applies when config.json is missing or does not say where the password is.
	DefaultPassword = "Keyring(sudomcp)" //nolint:gosec // G101: only a name.
	// MinTimeout is the shortest timeout that config.json may set.
	MinTimeout = time.Second
	// MaxTimeout is the longest timeout that config.json may set.
	MaxTimeout = 24 * time.Hour

	appDirName     = "sudomcp"
	configFileName = "config.json"
	fallbackSubdir = ".config"
	envXDGConfig   = "XDG_CONFIG_HOME"
	envHome        = "HOME"
	readExtraByte  = 1
)

// Loaded holds validated configuration data including the resolved credential.
type Loaded struct {
	SudoPath         string
	SensitiveEnvName string
	Password         Secret
	// Timeout is zero when the default applies.
	Timeout time.Duration
}

// Settings holds validated configuration data without the credential.
type Settings struct {
	SudoPath       string
	PasswordSource PasswordSource
	// PasswordName is the name in the keyring or of the environment variable.
	PasswordName string
}

// Status summarizes configuration and sudo health without retaining credentials.
type Status struct {
	ConfigPath      string
	SudoPath        string
	PasswordSource  PasswordSource
	ConfigFileFound bool
	ConfigValid     bool
	SudoAvailable   bool
}

// ResolvePath determines the XDG configuration file path.
func ResolvePath(lookupEnv func(string) (string, bool)) (string, error) {
	if lookupEnv == nil {
		return "", fmt.Errorf("%w: environment lookup unavailable", ErrUnsafePath)
	}

	baseDir, err := resolveBaseDir(lookupEnv)
	if err != nil {
		return "", err
	}

	return filepath.Join(baseDir, appDirName, configFileName), nil
}

// Load validates the configuration, if there is one, and sudo, and then reads the credential.
func Load(sys System) (Loaded, error) {
	settings, err := loadValidatedRaw(sys)
	if err != nil {
		return Loaded{}, err
	}

	secret, err := settings.password.resolve(sys)
	if err != nil {
		return Loaded{}, err
	}

	return Loaded{
		SudoPath:         settings.sudoPath,
		SensitiveEnvName: settings.password.envName(),
		Password:         secret,
		Timeout:          settings.timeout,
	}, nil
}

// Inspect validates the configuration and sudo without reading the credential.
func Inspect(sys System) (Settings, error) {
	settings, err := loadValidatedRaw(sys)
	if err != nil {
		return Settings{}, err
	}

	return Settings{
		SudoPath:       settings.sudoPath,
		PasswordSource: settings.password.source,
		PasswordName:   settings.password.name,
	}, nil
}

// Check validates configuration structure and sudo availability without retaining secrets. It does
// not ask the keyring, which could open a prompt.
func Check(sys System) Status {
	settings, err := loadValidatedRaw(sys)
	if err != nil {
		return fallbackStatus(sys)
	}

	return Status{
		ConfigPath:      settings.configPath,
		SudoPath:        settings.sudoPath,
		PasswordSource:  settings.password.source,
		ConfigFileFound: settings.fileFound,
		ConfigValid:     settings.password.checkEnvironment(sys) == nil,
		SudoAvailable:   true,
	}
}

func fallbackStatus(sys System) Status {
	cfgPath, errPath := ResolvePath(sys.LookupEnv)
	if errPath != nil {
		cfgPath = ""
	}

	sudoPath, errSudo := ResolveSudoPath("", sys)

	return Status{
		ConfigPath:    cfgPath,
		SudoPath:      sudoPath,
		ConfigValid:   false,
		SudoAvailable: errSudo == nil,
	}
}

func wrapError(sentinel sentinelError, cause error) error {
	return fmt.Errorf("%w: %w", sentinel, cause)
}

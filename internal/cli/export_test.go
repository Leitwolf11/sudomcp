// SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
// SPDX-License-Identifier: ISC OR 0BSD

//go:build linux

package cli

// ReadHidden gives the tests a terminal of their own.
//
//nolint:gochecknoglobals // Exists in tests only.
var ReadHidden = readHidden

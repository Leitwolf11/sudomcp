<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Changelog

All notable changes to SudoMCP by Leitwolf are documented in this file.

This project adheres to [Semantic Versioning 2.0.0](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-26

The versions 1.0.0 and 1.1.0 were published by mistake and are retracted. This version has the
content of 1.1.0, and the changes below are those since 1.0.0. While the version begins with 0, the
command line and the configuration can change with every minor version.

### Added

- The password comes from the keyring by default, through the Secret Service. `sudomcp password set`
  asks for it in the terminal, checks it with `sudo` and stores it, `sudomcp password delete` removes
  it.
- `config.json` is optional, and so is every property in it. The new property `timeout` sets how long
  to wait for a command.
- The approval prompt warns about shells, interpreters, and commands that destroy data, change access
  or stop the system.
- `sudo_info` tells where the password comes from and whether there is a configuration file.
- Release archives contain the licenses of all libraries in the program.

### Changed

- **The server starts with `sudomcp serve`.** Add `"args": ["serve"]` to your MCP client.
- Commands have 30 minutes instead of 120 seconds.
- Programs are no longer refused by name. The list could be avoided, for example with
  `env bash`, and the documentation promised more than it did.

### Fixed

- A command that took longer than the timeout lost its output and could break off halfway, for example
  during a system upgrade. It now runs to its end, and the result says `still_running`.
- With a `NOPASSWD` rule for one command, all other commands failed with "a password is required".

## [1.0.0] - 2026-12-26 [YANKED]

### Added

- Initial Linux-only MCP `stdio` server using the official MCP Go SDK.
- `sudo_exec` tool with mandatory per-operation MCP Elicitation Form Mode approval (supporting
  both legacy server-initiated elicitation and MCP `2026-07-28` single-use HMAC-authenticated
  multi-round-trip approval requests).
- `sudo_info` tool reporting server version, platform, capabilities, elicitation availability,
  `sudo` availability, and configuration validity without disclosing secrets.
- Strict XDG configuration loader (`0700` directory, `0600` file, ownership checks,
  `O_NOFOLLOW` symlink rejection, bounded size, strict JSON validation rejecting unknown,
  duplicate, and trailing tokens, `Environment(name)` resolution without shell evaluation, and
  root-owned `sudo` binary validation).
- Command validation, policy enforcement prohibiting unrestricted shells and privilege
  delegation chains, and operation-bound approval fingerprinting.
- Context-aware process execution with concurrency limiting, timeouts, cancellation handling,
  bounded output capture, sanitized child environments, and immediate `sudo -k` timestamp
  invalidation.
- Structured, redacted `log/slog` logging exclusively to `stderr`.
- Comprehensive unit, integration, and fuzz tests plus CI, security, REUSE, and documentation
  quality workflows.

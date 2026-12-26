<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# SudoMCP Architecture

SudoMCP separates every security-sensitive responsibility into small, focused internal packages
with explicit dependencies and zero global mutable state.

## Package Layout

| Package | Responsibility |
| --- | --- |
| `cmd/sudomcp` | Entry point |
| `internal/cli` | Cobra commands, the hidden password prompt, signals |
| `internal/server` | MCP server, refusal to run as root, the tools `sudo_exec` and `sudo_info` |
| `internal/validation` | Form of commands, arguments, paths and names |
| `internal/risk` | Warnings about commands that deserve a second look |
| `internal/authorization` | Binding of an approval to one exact command |
| `internal/approval` | Elicitation prompts and single-use HMAC challenge tokens |
| `internal/config` | Defaults, path, permission and ownership checks, strict JSON, `sudo` validation |
| `internal/keyring` | Secret Service, with a limit for the answer |
| `internal/executor` | Running `sudo`, bounded output, commands that outlive their caller |
| `internal/logging` | Structured JSON logs on standard error with redaction |
| `internal/version` | Build metadata |

## The Way of a Command

1. **Validation:** the form of the command and its arguments.
2. **Fingerprint:** SHA-256 over the length-prefixed command and arguments.
3. **Approval:** the client shows the warnings, the program, all arguments and the consequences. With
   protocol `2026-07-28`, SudoMCP issues a challenge that is single-use, limited in time and
   authenticated with HMAC-SHA256. Earlier protocols get a direct `elicitation/create` request.
   Everything but a clear approval ends here.
4. **Binding:** the approval has to match the fingerprint.
5. **Password:** only now the configuration is loaded and the keyring asked.
6. **Execution:** `sudo -n` first, then with the password if `sudo` asks for it. See
   [Sudoers Behavior](configuration.md#sudoers-behavior). The command runs detached from the request,
   so that neither the timeout nor a cancellation breaks it off.
7. **Log:** operation ID, status, exit code and duration on standard error, without the command's
   output and without secrets.

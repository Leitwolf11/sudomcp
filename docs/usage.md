<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Usage Guide

## MCP Client Configuration

SudoMCP communicates strictly over MCP `stdio`. Configure your MCP client to spawn the
`sudomcp serve`.

### Standard `mcpServers` JSON Format

```json
{
  "mcpServers": {
    "sudomcp": {
      "command": "sudomcp",
      "args": ["serve"]
    }
  }
}
```

### VS Code `.vscode/mcp.json` Format

```json
{
  "servers": {
    "sudomcp": {
      "type": "stdio",
      "command": "sudomcp",
      "args": ["serve"]
    }
  }
}
```

### TOML-Based MCP Clients

```toml
[mcp_servers.sudomcp]
command = "sudomcp"
args = ["serve"]
```

## Command Line

| Command | What it does |
| --- | --- |
| `sudomcp serve` | Runs the MCP server on standard input and output |
| `sudomcp password set` | Asks for the password, checks it with `sudo` and stores it in the keyring |
| `sudomcp password delete` | Removes the password from the keyring |
| `sudomcp completion <shell>` | Prints the completion script for `bash`, `zsh`, `fish` or `powershell` |
| `sudomcp --version` | Prints the version |

## Available Tools

### `sudo_info`

Returns non-sensitive server diagnostics without prompting for approval or loading secrets:

```json
{
  "version": "v1.1.0",
  "os": "linux",
  "arch": "amd64",
  "password_source": "keyring",
  "capabilities": [
    "tools",
    "elicitation_form_required"
  ],
  "elicitation_supported": true,
  "sudo_available": true,
  "config_valid": true,
  "config_file_found": false
}
```

### `sudo_exec`

Executes a single privileged command using separate executable and argument fields.

Example input:

```json
{
  "command": "pacman",
  "args": ["-S", "--noconfirm", "firefox"]
}
```

Example structured output:

```json
{
  "stdout": "",
  "stderr": "",
  "status": "succeeded",
  "exit_code": 0,
  "duration_ms": 1420,
  "timed_out": false,
  "canceled": false,
  "truncated": false,
  "still_running": false
}
```

#### Important Notes on `sudo_exec`

- Every invocation triggers a fresh MCP Elicitation Form Mode approval prompt rendered by your
  MCP client.
- If your MCP client does not support MCP Elicitation Form Mode, `sudo_exec` rejects the
  request automatically.
- Tool annotations (`readOnlyHint: false`, `destructiveHint: true`, `idempotentHint: false`,
  `openWorldHint: true`) are informational hints only and do not replace server-side
  authorization or user approval.
- Commands have no terminal and no input. Use the options that answer questions in advance, such as
  `--noconfirm` or `-y`.
- `still_running: true` means that the command goes on after this answer. See
  [Timeout](configuration.md#timeout).
- Shells, interpreters, and commands that delete data, change access or stop the system get a
  warning in the approval prompt. The list is a help for the eye: a command without a warning is
  not safe for that reason.
- Commands run directly without shell parsing: shell pipelines (`|`), chains (`&&`, `;`),
  command substitution, and glob wildcards are not expanded.
- Arbitrary command output cannot be guaranteed to be free of sensitive information; review
  commands carefully before approving execution.

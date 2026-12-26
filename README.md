<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# SudoMCP by Leitwolf

SudoMCP is a Linux-only Model Context Protocol (MCP) stdio server that lets AI agents run commands
through `sudo`, each after your approval. You do not type your password every time: it comes from
your keyring.

> **What the approval is for:** it protects you from an agent's mistakes, not from a hostile agent.
> Everything that runs as your user, the agent included, can ask an unlocked keyring for the
> password or answer the approval prompt itself. SudoMCP is not a sandbox. Read
> [docs/security.md](docs/security.md) before you use it.

## Key Properties

- **Approval for every command**, through MCP Elicitation Form Mode, bound to the exact command
  and usable once. Commands that can do great harm carry a warning.
- **The password stays in the keyring** (GNOME Keyring, KWallet, KeePassXC, through the Secret
  Service). An environment variable works where there is no desktop.
- **`NOPASSWD` is respected:** `sudo` decides whether it needs the password, and only then gets it.
- **Long commands are not broken off.** After the timeout the client gets an answer, and the
  command, such as a system upgrade, goes on.
- **Fails closed:** without a client that can ask you, without your approval, or with an unsafe
  configuration, nothing runs.
- **No shell in between:** the program and its arguments go to `sudo` as separate values.
- **No network, no GUI toolkit, no telemetry.** Standard output carries MCP only, logs go to
  standard error.

## Installation

Installation does not require root privileges and respects `GOBIN` and `GOPATH`.

### Install the Latest Version

```bash
go install github.com/leitwolf11/sudomcp/cmd/sudomcp@latest
```

### Install a Specific Version

```bash
go install github.com/leitwolf11/sudomcp/cmd/sudomcp@v0.1.0
```

### Install from a Local Checkout

```bash
go install ./cmd/sudomcp
```

### Build from Source

```bash
go build ./cmd/sudomcp
```

## Set Up

1. Store your password in the keyring. SudoMCP asks for it in the terminal and checks it with
   `sudo` first:

   ```bash
   sudomcp password set
   ```

   `sudo` normally wants your own password, not the one of root.

2. Add the server to your MCP client:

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

That is all: a configuration file is optional. [docs/configuration.md](docs/configuration.md) says
what it can change. `sudomcp password delete` removes the password again.

See [docs/usage.md](docs/usage.md) for client-specific configuration formats and tool schemas.

## MCP Tools

| Tool | Description | Approval |
| --- | --- | --- |
| `sudo_exec` | Execute an authorized privileged Linux command | Mandatory |
| `sudo_info` | Return server, capability, sudo, and configuration status | Not required |

## Security Limitations

- MCP Elicitation cannot prove that a person answered. A client, or a program that controls your
  desktop, can approve in your place.
- Programs of the same user can read an unlocked keyring, environment variables and configuration
  files of that user.
- Privileged commands can do anything, cannot be undone by SudoMCP, and cannot be stopped by it
  once they run.
- The output of a command goes to the agent and can contain sensitive data.
- Go cannot guarantee that every copy of the password is erased from memory.

## Documentation

- [Architecture](docs/architecture.md)
- [Configuration](docs/configuration.md)
- [Usage](docs/usage.md)
- [Security](docs/security.md)
- [Security Policy](SECURITY.md)
- [Contributing](CONTRIBUTING.md)
- [Changelog](CHANGELOG.md)

## Licensing

SudoMCP by Leitwolf is dual-licensed under `ISC OR 0BSD`. See [LICENSE](LICENSE),
`LICENSES/ISC.txt`, and `LICENSES/0BSD.txt`. Contributions require Developer Certificate of
Origin (DCO) sign-off; see [CONTRIBUTING.md](CONTRIBUTING.md) and [DCO](DCO).

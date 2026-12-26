<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Configuration Guide

`config.json` is optional. Without it, SudoMCP takes the password from the keyring entry `sudomcp`,
finds `sudo` through `PATH` and waits up to 30 minutes for a command.

A file that exists but is unreadable, invalid or has unsafe permissions is an error. SudoMCP never
falls back to the defaults in that case.

## Configuration File Path

1. If `XDG_CONFIG_HOME` is a clean absolute path: `$XDG_CONFIG_HOME/sudomcp/config.json`
2. Otherwise: `$HOME/.config/sudomcp/config.json`

## Filesystem Permissions and Ownership

SudoMCP enforces strict filesystem checks before reading configuration data:

- The `sudomcp` configuration directory must be a real directory (not a symbolic link), owned
  by the current effective user ID, with exact mode `0700`.
- `config.json` is opened with `O_NOFOLLOW` to reject symbolic links, must be a regular file,
  owned by the current effective user ID, with exact mode `0600`, and at most `16 KiB` in size.

Create the directory and file securely:

```bash
mkdir -p -m 0700 "${XDG_CONFIG_HOME:-$HOME/.config}/sudomcp"
install -m 0600 config.example.json "${XDG_CONFIG_HOME:-$HOME/.config}/sudomcp/config.json"
```

Never commit actual `config.json` files or real credentials to Git.

## Schema and Properties

| Property | Default | Description |
| --- | --- | --- |
| `password` | `Keyring(sudomcp)` | Where the password is |
| `sudo` | Resolved via `PATH` | Absolute path to a trusted `sudo` binary |
| `timeout` | `30m` | How long to wait for a command, from `1s` to `24h` |

All values are strings, and every property is optional:

```json
{
  "password": "Keyring(sudomcp)",
  "sudo": "/usr/bin/sudo",
  "timeout": "45m"
}
```

## Where the Password Comes From

`sudo` normally wants the password of the **invoking user**, not the one of `root`, unless
`sudoers` sets `rootpw` or `targetpw`.

### `Keyring(NAME)`: the Default

The password is an entry of the Secret Service, which GNOME Keyring, KWallet and KeePassXC offer.
It is encrypted on disk, and it does not end up in a repository or a backup of your settings.

- `sudomcp password set` asks for the password in the terminal, checks it once with `sudo` and
  stores it. It cannot be piped in or given as an argument.
- `sudomcp password delete` removes it.
- `NAME` has 1 to 128 letters, digits, dots, underscores or hyphens. The entry has the attributes
  `service=NAME` and `username=sudo`.
- When the keyring is locked, your desktop asks you to unlock it. Without an answer within 60
  seconds, or without a keyring, the command does not run.

### `Environment(NAME)`: Without a Desktop

The variable has to be in the environment of `sudomcp serve`. `NAME` must match
`^[A-Za-z_][A-Za-z0-9_]*$` and have at most 256 bytes. An unset or empty variable is an error.
SudoMCP removes the variable from the environment of the commands. If the agent starts SudoMCP, the
agent has the variable too.

### Plain Text

Any other value is the password itself. It works, but every program of your user can read the file.
Prefer the keyring. A password that begins with `Keyring(` or `Environment(` cannot be written this
way.

The password never appears in error messages, logs or process arguments.

## Sudo Executable Validation

- If `sudo` is omitted, SudoMCP resolves `sudo` using `exec.LookPath("sudo")`.
- An explicitly configured `sudo` path must be a normalized absolute path; relative paths are
  rejected.
- After resolving symbolic links, the target binary must be a regular file owned by `root`
  (UID `0`), executable, and neither group-writable nor world-writable.
- Any validation failure follows a fail-closed policy.

## JSON Validation Rules

SudoMCP parses `config.json` with a strict token-level decoder and rejects:

- Empty or oversized files (`> 16 KiB`).
- Invalid JSON syntax or non-object top-level values.
- Unknown properties outside `password`, `sudo` and `timeout`.
- Duplicate properties (for example, two `password` keys).
- Property values that are not strings, and timeouts out of range.
- Unexpected trailing JSON tokens.

## Sudoers Behavior

`sudo` itself decides whether a command needs the password:

1. SudoMCP runs `sudo -k -n -- <command> <args...>`. If `NOPASSWD` applies, the command runs, and
   the password is not used at all.
2. If `sudo` answers only that a password is required, it has not started the command. SudoMCP then
   runs `sudo -k -S -p "" -- <command> <args...>` and writes the password to standard input, where
   `sudo` reads it.

Any other failure is the result of the command and is never tried again. Afterwards `sudo -k`
forgets the authentication. Commands run with `LC_ALL=C.UTF-8`, so that the answers of `sudo` are
in English. This works with `sudo`. The answer of `sudo-rs` is supported according to its source
code and is not tested against a real installation yet.

## Timeout

An unprivileged process cannot stop one that runs as root, and closing its output could break it
halfway. When the timeout passes or the client cancels, SudoMCP therefore answers with the output
so far and `still_running: true`, and lets the command end. Until then no other command starts.
Keep the MCP client open during a long command: when the server ends, the command loses its output.

## Logging Level

Set `SUDOMCP_LOG_LEVEL` to `DEBUG`, `INFO` (default), `WARN`, or `ERROR` to control structured
logging on `stderr`.

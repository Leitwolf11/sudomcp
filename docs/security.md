<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Security Model and Limitations

## What SudoMCP Protects From

The approval shows you each command before it runs as root. That stops an agent that is **mistaken**.
It does not stop an agent that is **hostile**, for example because a web page or a document told it
what to do: such an agent runs as your user, and your user can read the unlocked keyring and answer
prompts.

Only something that programs of your user cannot do closes that gap, such as touching a security
key. With `pam-u2f` or a fingerprint reader set up for `sudo`, use `sudo` directly.

If your agent needs a few commands only, `NOPASSWD` rules for exactly these commands are the better
choice. SudoMCP respects them, and no password has to be stored.

## Controls

1. **Not as root:** SudoMCP refuses to start with the effective user ID `0`.
2. **Standard input and output only:** there are no sockets for clients and no network access. The
   keyring is reached through the D-Bus session of your user.
3. **Approval:** every `sudo_exec` needs a fresh approval, bound to the SHA-256 fingerprint of
   the command and its arguments. Nothing is approved in advance, for later or twice.
4. **Warnings, not a list of forbidden programs:** version 1.0.0 refused shells by name, which
   `env bash` got around. Any program may run if you approve it, and risky ones are pointed out.
5. **Password handling:** the password is read after the approval, never written to logs, arguments
   or the environment of commands, and overwritten in memory after use. It reaches standard input
   only after `sudo` said that it needs it.
6. **Bounds:** one command at a time, 120 seconds for the approval, 30 minutes for a command unless
   configured otherwise, and 1 MiB for each of the two output streams.
7. **The policy of the system stays in force:** SudoMCP changes neither `sudoers` nor PAM.

## Documented Security Limitations

Understand and accept every limitation below before deploying SudoMCP:

- **No cryptographic proof of human approval:** MCP Elicitation cannot independently prove that
  an approval response originated from a human operator.
- **Trusted MCP client boundary:** A malicious or compromised MCP client can misrepresent user
  approval to SudoMCP.
- **Same-user process visibility:** Processes running under the same Linux user identity can
  read the same `0600` credential files and inspect same-user environment data. File
  permissions alone do not isolate processes running under the same UID.
- **An unlocked keyring is not a security boundary either:** it protects the password on disk, but
  programs of the same user can ask for it while you are logged in. Environment variables are even
  easier to read.
- **Plaintext credential risks:** Storing passwords in plaintext files carries credential
  disclosure risk. Prefer tightly scoped `sudoers` rules and secure operating system
  authentication mechanisms whenever your workflow permits.
- **Go memory erasure limits:** Although SudoMCP explicitly zeroes password byte slices, Go's
  garbage collector and runtime cannot guarantee complete removal of every historical copy of
  a credential from process memory.
- **Unpredictable privileged side effects:** Arbitrary privileged commands can alter system
  state in ways that cannot be predicted or reversed.
- **No cancellation:** SudoMCP runs unprivileged and cannot stop a command that runs as `root`. A
  canceled command goes on until it ends.
- **Sensitive command output:** SudoMCP never intentionally inserts credentials into tool
  results, but arbitrary command output cannot be guaranteed to be free of sensitive
  information read from the host system.
- **Not a security sandbox:** SudoMCP must never be treated or advertised as a sandbox or
  isolation mechanism.

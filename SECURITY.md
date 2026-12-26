<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Security Policy

## Supported Versions

Security fixes are provided for the latest release series on supported Linux architectures.

| Version | Supported |
| --- | --- |
| Latest `v1.x` / `main` | Yes |
| Older minor or major releases | No |

## Reporting a Vulnerability

Do **not** open a public GitHub issue for security vulnerabilities.

Instead, report vulnerabilities privately through one of these channels:

1. **GitHub Private Vulnerability Reporting** in the `Leitwolf11/sudomcp` repository Security
   tab (preferred).
2. **Email** to `leitwolf1112@gmail.com` with the subject prefix `[SECURITY]`.

Include:

- A clear description of the vulnerability and affected component.
- Steps to reproduce using non-sensitive placeholder data.
- Potential impact and any suggested remediation.

Never include real passwords, personal credentials, or private `config.json` files in a
vulnerability report.

## Response Process

- Maintainers review reports promptly and coordinate remediation privately.
- Confirmed security fixes include regression tests where applicable.
- Security advisories and release notes are published once a fix is ready.

## Known Security Limitations

SudoMCP is **not** a security sandbox or operating system isolation boundary. Review the full
threat model and documented limitations in [docs/security.md](docs/security.md):

- The approval protects from an agent's mistakes, not from a hostile agent or client.
- Programs of the same user can read an unlocked keyring, configuration files and environment
  variables, and Go cannot guarantee that every copy of the password is erased from memory.
- Privileged commands can do anything, cannot be undone, and cannot be stopped by SudoMCP.
- The output of a command can contain sensitive data.

<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Contributing to SudoMCP by Leitwolf

Thank you for your interest in contributing to SudoMCP. Security, correctness, maintainability,
American English documentation quality, and license compliance are mandatory for all changes.

## Language and Formatting

- Author all code comments, GoDoc comments, documentation, commit messages, pull request
  descriptions, and issue descriptions in American English (`en-US`).
- Use UTF-8 encoding and LF line endings (`.editorconfig` and `.gitattributes`).
- Format Go files using `golangci-lint fmt` (`gofumpt`, `gci`, and `golines`).

## Licensing and REUSE Compliance

- All new project-authored files must be dual-licensed under `ISC OR 0BSD`.
- Every file must include valid SPDX copyright and license headers or be covered by
  `REUSE.toml`.
- Verify compliance locally with `reuse lint`.

## Developer Certificate of Origin (DCO)

Every commit must include a valid `Signed-off-by` trailer certifying the terms in [DCO](DCO):

```text
Signed-off-by: Your Name <your.email@example.com>
```

Use `git commit -s` when committing changes. DCO sign-off certifies your right to submit the
contribution and is separate from cryptographic commit signing. Do not sign off on behalf of
other authors without proper authorization.

## Local Validation Checklist

Run all applicable quality gates before opening a pull request:

```bash
go mod verify
go mod tidy -diff
go build ./...
go vet ./...
go test -shuffle=on ./...
go test -race -shuffle=on ./...
go test -covermode=atomic -coverprofile=coverage.out ./...
govulncheck ./...
golangci-lint config verify
golangci-lint run ./...
golangci-lint fmt --diff
actionlint
zizmor --pedantic .github/workflows/
reuse lint
vale .
cspell .
markdownlint-cli2
alex .
```

## Pull Request Expectations

- Explain the purpose and scope of the change.
- Document security implications and breaking changes explicitly.
- Maintain at least 95% overall statement coverage with zero coverage regression.
- Never commit credentials, secrets, or real `config.json` files.
- Never suppress lint or security findings without a specific linter identifier and a clear
  technical justification.

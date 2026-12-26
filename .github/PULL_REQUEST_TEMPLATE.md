<!--
SPDX-FileCopyrightText: 2026 Leitwolf <leitwolf1112@gmail.com>
SPDX-License-Identifier: ISC OR 0BSD
-->

# Pull Request

## Summary

Describe the change and its purpose clearly in American English.

## Security Implications

Explain any impact on privilege handling, approval enforcement, credential security,
configuration validation, process execution, or logging. Write `None` if not applicable.

## Breaking Changes

Document any breaking changes to CLI behavior, configuration schema, MCP tools, or schemas.
Write `None` if not applicable.

## Testing

- [ ] Unit and integration tests added or updated.
- [ ] `go test -race -shuffle=on ./...` passes.
- [ ] Overall statement coverage remains at or above 95% with no regressions.

## Compliance Checklist

- [ ] All commits include a valid DCO `Signed-off-by` trailer (`git commit -s`).
- [ ] All new or modified files satisfy `reuse lint` (`ISC OR 0BSD`).
- [ ] `golangci-lint run ./...` and `golangci-lint fmt --diff` report zero findings.
- [ ] Documentation updated and passes `vale`, `cspell`, `markdownlint-cli2`, and `alex`.
- [ ] No credentials, secrets, or personal configuration files are included.

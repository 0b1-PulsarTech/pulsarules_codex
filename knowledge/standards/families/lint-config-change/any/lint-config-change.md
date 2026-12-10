---
id: lint-config-change
name: Lint configuration changes
description: A commit that weakens a lint or governance configuration states why in its body, and code is fixed before a rule is excluded.
tags:
    - git
    - lint
analyzers:
    - lint-config-change
    - override-reason
target: rules/process/lint-config-change.md
---

# Lint configuration changes

> Adding an exclusion, a disabled linter, `severity: off`, or a severity downgrade changes what the
> gate protects. Fix the code first; when the exclusion is right, the commit body says why.

## When

- Adding a linter to `linters.disable` or an entry to the exclusions of `.golangci.yml`.
- Removing a linter from `enable`, lowering `linters.default`, or turning on v1 `disable-all` or `fast` in `.golangci.yml`.
- Adding `enabled: false`, `severity: off` or a lower severity to `.pulsarules.yaml`.
- A lint finding looks easier to silence than to fix.

## Clauses

### fix-the-code-first

### scope-exclusion-narrowly

### reason-in-commit-body

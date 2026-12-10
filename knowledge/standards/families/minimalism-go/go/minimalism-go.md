---
id: minimalism-go
name: Code minimalism - Go tooling
description: The Go instantiation of the neutral function-scope minimalism rule - use go_symbol_references (the gopls MCP) to find every caller before patching a shared symbol, and let cyclop/funlen/nestif/unused/unparam machine-check the ladder and dead-code cleanup.
tags:
    - go
    - minimalism
dependencies:
    - effective-go
linters:
    - cyclop
    - funlen
    - nestif
    - unused
    - unparam
target: rules/style/minimalism-go.md
---

# Code minimalism - Go tooling

> In a Go project, `go_symbol_references` (the gopls MCP) is the references search that finds every
> caller of a shared symbol before you patch it; `cyclop`/`funlen`/`nestif` machine-check the
> decision ladder's "smallest fix" outcome, and `unused`/`unparam` machine-check dead-code deletion.
> This is the Go instantiation of [[minimalism]]'s neutral contract; run both together.

## When

- Writing or editing any Go function/method body.
- About to patch a shared symbol that has more than one caller.
- Reviewing a Go diff for bloat / over-engineering / speculative generality.

## Clauses

### reference-search-before-patch

### function-size-thresholds

### delete-dead-code

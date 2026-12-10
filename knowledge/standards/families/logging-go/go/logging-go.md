---
id: logging-go
name: Logging - log/slog
description: log/slog only, typed attributes (never positional), lowercase snake_case-keyed messages, slog.SetDefault only in main(). The Go instantiation of the neutral logging rule.
tags:
    - go
    - logging
linters:
    - sloglint
    - forbidigo
target: rules/domain/logging-go.md
---

# Logging - log/slog

> `log/slog` only, typed attributes (never positional), lowercase no-trailing-punctuation messages
> with `snake_case` keys, `slog.SetDefault` only in `main()`. This is the Go instantiation of
> [[logging]]'s neutral contract.

## When

- Adding any log statement in Go production code.
- Choosing a logger source (global vs injected) in Go.

## Clauses

### slog-only-injected

### typed-attributes-only

### log-error-once

### lowercase-short-messages

### setdefault-in-main

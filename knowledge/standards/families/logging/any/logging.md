---
id: logging
name: Logging
description: Structured, typed-attribute logging obtained via constructor/context injection (never a library-global); one log per error at the chain top; no secrets/PII. Language-neutral hygiene; see logging-go for the log/slog instantiation.
tags:
    - logging
analyzers:
    - interpolated-log
enforced_by:
    "typed-attributes": [interpolated-log]
target: rules/domain/logging.md
---

# Logging

> One structured logger, taking typed attributes (never a formatted/positional message), obtained by
> constructor or context injection rather than a library-global; one log per error at the chain top;
> no secrets/PII.

## When

- Adding any log statement in production code.
- Deciding a log level or whether to log vs return.
- Choosing a logger source (global vs injected).

## Clauses

### inject-the-logger

### typed-attributes

### log-error-once

### never-log-secrets

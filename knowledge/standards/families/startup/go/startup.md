---
id: startup
name: Startup
description: Zero side effects at package load / in init(); panic only in main(); all I/O and env reads happen inside the bootstrap composition root.
tags:
    - go
    - startup
dependencies:
    - dependency-injection
target: rules/domain/startup.md
---

# Startup

> Zero side effects at package load / in `init()`; `panic` only in `main()` boot; all I/O,
> connections, goroutines, and env reads happen inside `main()` -> the bootstrap composition root.

## When

- Writing `main()` or any `internal/bootstrap/` file.
- Adding an `init()` function.
- Deciding where connections, goroutines, or env reads happen.

## Clauses

### import-time-purity

### keep-main-thin

### effects-inside-main

### setdefault-in-main-first

### no-package-level-state

---
id: embedded-migrations
name: Embedded migrations & runner
description: SQL migrations embedded via //go:embed and applied by an in-house runner at startup (gated). Atlas generates files at build time; the runtime applier is the in-house migrator.
tags:
    - go
    - database
dependencies:
    - database
    - startup
target: patterns/bootstrap/embedded-migrations.md
---

# Embedded migrations & runner

> SQL migrations are embedded into the binary with `//go:embed` and applied by an in-house runner at
> startup (gated by a flag). Atlas generates the SQL files at build time; the runtime applier is the
> in-house migrator, not Atlas.

## Applies to

## When

- Embedding SQL migrations into the binary.
- Applying migrations at startup.

## Clauses

### embed-and-runner

### gate-at-startup

### atlas-build-time-only

### applied-files-immutable

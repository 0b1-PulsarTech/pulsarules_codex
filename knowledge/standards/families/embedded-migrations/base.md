---
family: embedded-migrations
languages: [go]
---

# Embedded migrations family

## Applies to

Reference tools: Atlas (generation); `embed`; an in-house `migrator` with a dialect abstraction.

## Clauses

### embed-and-runner

Embed the migrations via `//go:embed` and apply them with a dialect-abstracted in-house runner.

### gate-at-startup

Gate migration application at startup by config or flag, never unconditionally.

### atlas-build-time-only

Use Atlas at build time only, to generate files; never run it at runtime.

### applied-files-immutable

Never edit an applied migration file in place; add a new file.

---
family: app-skeleton
languages: [go]
---

# App skeleton family

## Applies to

## Clauses

### allowed-directories

Keep a new binary's top-level directories inside the allowed set (see [[code-placement]]), and never put schema, migrations or codegen in `build/`.

### skeleton-files

Start from the `apps/<name>/` (or `cmd/<name>/`) skeleton with the six bootstrap files, plus `conf.toml.example`, a Containerfile and Taskfile/compose entries.

### workspace-registration

Add the binary to `go.work` (monorepo) or `go.mod` (single module).

### library-boots-nothing

Start servers and run migrations from the binary, never from a library.

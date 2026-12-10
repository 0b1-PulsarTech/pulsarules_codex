---
id: app-skeleton
name: App skeleton
description: New deployable binary skeleton with own go.mod, main.go, internal layout, Containerfile (or Dockerfile), and Taskfile/compose entries.
tags:
    - go
    - bootstrap
    - layout
dependencies:
    - code-placement
composes:
    - bootstrap-and-di
target: patterns/bootstrap/app-skeleton.md
---

# App skeleton

> New deployable binary skeleton: own `go.mod`, `main.go`, `internal/{bootstrap,domain,infra,
> transport}`, `appconf/`, Containerfile, Taskfile/compose entries.

## Applies to

## When

- Bootstrapping a new deployable binary under `apps/` (monorepo) or `cmd/<name>/` (single module).

## Clauses

### allowed-directories

### skeleton-files

### workspace-registration

### library-boots-nothing

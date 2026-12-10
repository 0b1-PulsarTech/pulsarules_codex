---
id: code-placement-monorepo
name: Code placement - monorepo layout
description: The apps/libs/tools/build/database/test monorepo - one go.mod per module joined by a root go.work, one composition root per app, concrete directory map for the code-placement invariants.
tags:
    - go
    - layout
    - monorepo
linters:
    - depguard
analyzers:
    - arch-boundary
    - import-cycle
    - package-file-count
enforced_by:
    "keep-go-package": [package-file-count]
target: rules/architecture/code-placement-monorepo.md
---

# Code placement - monorepo layout

> The multi-module monorepo: `apps/` + `libs/` + `tools/` + `build/` + `database/` + `test/`, each
> module carrying its own `go.mod`, all joined by a single root `go.work`. This is the monorepo
> concrete instantiation of [[code-placement]]'s language-neutral invariants (one-way
> apps-depend-on-libs, non-API under `internal/`, capability-named packages, the composition root
> kept separate from library code).

## When

- Creating a new module, app, or lib.
- Deciding where a file or package belongs.
- Adding a cross-module dependency.
- Reviewing layout for boundary violations.

## Clauses

### top-level-dirs

### app-own-module

### apps-may-import

### join-modules-in-go-work

### database-owns-schema

### app-internal-layout

### keep-go-package

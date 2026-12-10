---
id: code-placement-inner-modules
name: Code placement - single repo with inner modules
description: One repository with several inner Go modules joined by a root go.work - cmd/internal/pkg inside each, deps via facade ports, replace directives for local cross-module deps; concrete directory map for the code-placement invariants.
tags:
    - go
    - layout
    - modules
linters:
    - depguard
analyzers:
    - arch-boundary
    - import-cycle
    - package-file-count
enforced_by:
    "keep-go-package": [package-file-count]
target: rules/architecture/code-placement-inner-modules.md
---

# Code placement - single repo with inner modules

> One repository containing several inner Go modules (each its own `go.mod`) joined by a root
> `go.work`, each module using the `cmd/` + `internal/` + `pkg/` layout. This is the inner-modules
> concrete instantiation of [[code-placement]]'s language-neutral invariants.

## When

- Creating a new inner module, app, or lib.
- Deciding where a file or package belongs.
- Adding a cross-module dependency.
- Reviewing layout for boundary violations.

## Clauses

### inner-module-layout

### public-api-lives

### binary-imports-library

### single-root-go-work

### keep-module-set

### app-internal-layout

### keep-go-package

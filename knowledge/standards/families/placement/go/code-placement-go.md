---
id: code-placement-go
target: rules/architecture/code-placement-go.md
name: Code placement - single Go module
description: The cmd/internal/pkg single-module layout - cmd/<binary> as the composition root, pkg/ for a reusable public API, internal/ for everything else, database/build placement for schema and migrations, go.mod registration. The Go concrete instantiation of code-placement.
tags:
    - go
    - layout
linters:
    - depguard
analyzers:
    - arch-boundary
    - import-cycle
    - package-file-count
    - top-level-dirs
enforced_by:
    "file-cap": [package-file-count]
---

# Code placement - single Go module

> A single Go module laid out as `cmd/` + `internal/` + `pkg/` + `build/`: binaries under
> `cmd/<binary>/`, a reusable library under `pkg/`, the rest under `internal/`.

## Words

- base_dirs: `cmd/`, `internal/`, `pkg/`, `build/`, `tools/` and `docs/`
- exe: under `cmd/<binary>/`, with `main.go` plus its own `internal/` (unless the active layout fixes the tree)
- wires: its dependencies
- build_holds: Dockerfiles, entrypoints, and init scripts
- tools: Taskfile, linter config, codegen
- member_check: registered in the root `go.mod`
- factory: constructor
- concrete: an exported field or raw-query method

## Applies to

Override: Applies to: a single-module Go project (one root `go.mod`). Composes with [[code-placement]] and [[dependency-rule-go]].
Why: Go's preamble names its composed rules, not a counterpart.

## When

- Creating a new module, app, or lib in a single-module Go project.
- Deciding where a file or package belongs.
- Adding a cross-package dependency.
- Reviewing layout for a boundary violation.

## Clauses

### top-level-dirs

### executable-entry

### build-tools-dirs

### schema-location

Fact: By default that is `build/{entschema,migrations}/`, query files included; generated query code lands in the infra package.

Forbidden: Schema, migrations, or codegen placed outside the layout's schema location (`build/{entschema,migrations}/` by default).

### app-tree

Override: Unless the active layout fixes the tree, the app internal layout is: `internal/bootstrap/`, `internal/domain/{entities,usecases/<feature>/,interop/}`, `internal/infra/repositories/<dbms>/<feature>repo/`, `internal/transport/{rest,grpc}/<feature>*/`.
Name each `<feature>` for its business capability, never a framework or technical layer.
Why: Go's app tree is a fixed `internal/` map, so the base sentence only names it.

### public-surface

Override: A reusable module lives under `pkg/`, exposing a public API with the rest under `internal/`, which the compiler enforces.
Why: Go's boundary is `pkg/` against `internal/`, not an entry file.

Forbidden: Exported API in a module root that should be under `internal/`.

Check: Non-API code is under `internal/`.

### workspace-member

Override: Register every new package's module in the root `go.mod`.
Why: Go has no member directory or sibling declaration; `go.mod` is the registry.

### file-cap

Override: Go enforcement of [[code-placement]] #5: `package-file-count` (default 10; `max_files` and `exempt` are configurable in `.pulsarules.yaml`).
Not counted: generated files, an ent schema directory (a strict majority of files embedding `ent.Schema`), files excluded by a `//go:build ignore` constraint, files whose name starts with `_` or `.`, files of the minority package in a directory, and directories Go ignores.
Role files (`ports.go`, `errors.go`, `models.go`) count toward the cap.
The cap is a ceiling, not a target: split along a real responsibility seam (the deletion test, the role files), and the new packages may sit well below 10.
Merging unrelated files, or renaming one into a role file, only to fit the cap is wrong, and a reviewer reports it.
Why: the analyzer's not-counted list and the role-file rule are Go facts.

### capability-name

See: [[code-placement]] clause 3

### dependency-direction

See: [[code-placement]] clause 1

Forbidden: `cmd/a` importing `cmd/b`; `pkg/` importing `cmd/`.

Check: No binary importing another binary; no `pkg/` importing `cmd/`.

### repo-constructor

---
id: code-placement-go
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
---

# Code placement - single Go module

> A single Go module laid out as `cmd/` + `internal/` + `pkg/` + `build/`: a deployable binary lives
> under `cmd/<binary>/` with `main.go` plus its own `internal/`; a reusable library lives under
> `pkg/`, exposing a public API with the rest under `internal/`. This is the Go concrete
> instantiation of [[code-placement]]'s language-neutral invariants.

Applies to: a single-module Go project (one root `go.mod`). Composes with [[code-placement]] and
[[dependency-rule-go]].

{{define "when"}}
- Creating a new module, app, or lib in a single-module Go project.
- Deciding where a file or package belongs.
- Adding a cross-package dependency.
- Reviewing layout for a boundary violation.
{{end}}

{{define "must"}}
1. New code goes only in the base top-level set - `cmd/`, `internal/`, `pkg/`, `build/`, `tools/`,
   `docs/` - plus the set the active layout adds. No other new top-level dirs.
2. A deployable binary lives under `cmd/<binary>/`, with `main.go` plus its own `internal/` (unless
   the active layout fixes the tree)
   - this is the entry point [[code-placement]] requires kept separate from library code. A reusable
   module lives under `pkg/`, exposing a public API with the rest under `internal/`; it never starts
   servers or runs migrations (see [[code-placement]]).
3. `build/` holds Dockerfiles, entrypoints, and init scripts - never schema, migrations, or codegen.
   `tools/` (Taskfile, linter config, codegen), where present, is never a runtime dependency.
4. Schema authoring, migrations, and query files live under `build/{entschema,migrations}/` unless
   the active layout places them elsewhere; never in both. Generated
   query code lands in the infra package.
5. Unless the active layout fixes the tree, the app internal layout is: `internal/bootstrap/`,
   `internal/domain/{entities,usecases/<feature>/,interop/}`,
   `internal/infra/repositories/<dbms>/<feature>repo/`,
   `internal/transport/{rest,grpc}/<feature>*/`.
   Name each `<feature>` for its business capability (see [[code-placement]]), never a framework or
   technical layer.
6. Repositories export nothing beyond their constructor; non-API code stays under `internal/`, which
   the compiler enforces as the boundary (see [[code-placement]]).
7. Register every new package's module in the root `go.mod`.
8. Go enforcement of [[code-placement]] #5: `package-file-count` (default 10; `max_files` and
   `exempt` are configurable in `.pulsarules.yaml`). Not counted: generated files, an ent schema
   directory (a strict majority of files embedding `ent.Schema`), files excluded by a
   `//go:build ignore` constraint, files whose name starts with `_` or `.`, files of the minority
   package in a directory, and directories Go ignores. Role files (`ports.go`, `errors.go`,
   `models.go`) count toward the cap. The cap is a ceiling, not a target: split along a real
   responsibility seam (the deletion test, the role files), and the new packages may sit well
   below 10. Merging unrelated files, or renaming one into a role file, only to fit the cap is
   wrong, and a reviewer reports it.
{{end}}

{{define "examples"}}
Clause 6 - a repository exports its constructor and the type it returns, with no exported field or
raw-query method; the layer above reads it through its own port.

Bad:

```go
package thingrepo

import "database/sql"

type Repo struct{ DB *sql.DB }

func (repo *Repo) RawQuery(query string) (*sql.Rows, error) { return repo.DB.Query(query) }
```

Good:

```go
package thingrepo

import "database/sql"

type Repo struct{ db *sql.DB }

func New(db *sql.DB) *Repo { return &Repo{db: db} }
```

Clause 2 - a library under `pkg/` exposes a public API and keeps the rest under `internal/`; it
starts nothing.

```go
// pkg/billing/client.go
package billing

type Transport interface{ Do(request []byte) ([]byte, error) }

type Client struct{ transport Transport }

func New(transport Transport) *Client { return &Client{transport: transport} }
```
{{end}}

{{define "forbidden"}}
- A new top-level directory outside the base set and the active layout's set.
- `cmd/a` importing `cmd/b`; `pkg/` importing `cmd/`.
- Exported API in a module root that should be under `internal/`.
- Schema, migrations, or codegen placed outside the layout's schema location
  (`build/{entschema,migrations}/` by default).
- Domain/infra/transport code placed outside the standard `internal/` app layout.
{{end}}

{{define "validation"}}
- [ ] New file/package lives under the base set (`cmd/`, `internal/`, `pkg/`, `build/`, `tools/`,
  `docs/`) or the active layout's set.
- [ ] No binary importing another binary; no `pkg/` importing `cmd/`.
- [ ] Non-API code is under `internal/`.
- [ ] Domain/infra/transport placed per the standard app layout, capability-named.
- [ ] `go.mod` registers every new package.
{{end}}

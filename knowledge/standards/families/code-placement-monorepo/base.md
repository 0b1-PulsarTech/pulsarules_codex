---
family: code-placement-monorepo
languages: [go]
---

# Code placement - monorepo layout family

## Applies to

Applies to: a monorepo where every deployable app and every shared library is its own Go module,
selected by the `monorepo` code-layout profile in `profiles.yaml`. That profile replaces the default
`code-placement` composition wholesale, so this file restates [[code-placement]]'s invariants in
their concrete monorepo form rather than relying on it being composed alongside.

## Clauses

### top-level-dirs

Top-level dirs are exactly `apps/`, `libs/`, `tools/`, `build/`, `database/`, `docs/`, `test/`.
No new top-level dirs.

- Forbidden: A new top-level dir outside the allowed set.

### app-own-module

Each app is its own module: `apps/<app>/go.mod`, the composition root at `apps/<app>/cmd/<app>`
([[code-placement]]'s entry point), the rest under `apps/<app>/internal/`. Shared code is its own
module under `libs/<lib>/`, exposing a public API with the rest under `internal/`; a lib never
starts servers or runs migrations.

- Check: Every app and lib is its own module joined by the root `go.work`.

- Check: Composition root at `apps/<app>/cmd/<app>`; non-API under `internal/`.

- Forbidden: An app module without its own `go.mod`, or an app importing another app's `internal/`.

### apps-may-import

`apps/*` may import `libs/*`; `libs/*` never import `apps/*`; no app imports another app - share
via a `libs/` module or a consumer-declared facade port whose contract carries only Connascence of
Name + Type (named interface + typed DTOs), per [[module-boundaries]].

- Forbidden: A `libs/` module importing an `apps/` module.

- Check: No app-to-app imports; `libs/*` never imports `apps/*`.

### join-modules-in-go-work

Join every module in the root `go.work`; `go.work` declares no out-of-repo packages (private deps
via `GOPRIVATE`). Cross-module local deps use a grouped `replace ( ... )` block per `go.mod` with
clean `../` relative paths (see [[build]]).

### database-owns-schema

`database/` owns schema authoring, migrations, and query files; `build/` owns
Dockerfiles/entrypoints; `tools/` (Taskfile, linters, codegen) is never a runtime dependency.
Cross-app integration tests live in the `test/` module.

- Forbidden: Schema/migrations placed under `build/` instead of `database/`.

- Check: `database/` holds schema/migrations; `tools/`/`build/` carry no runtime deps.

### app-internal-layout

App internal layout: `internal/bootstrap/`, `internal/domain/{entities,usecases/<feature>/,interop/}`,
`internal/infra/repositories/<dbms>/<feature>repo/`, `internal/transport/{rest,grpc}/<feature>*/`.
Keep non-API code under `internal/`; the compiler enforces the boundary. Name each `<feature>` for
its business capability, not a framework or technical layer (see [[code-placement]] and
[[module-boundaries]]).

- Forbidden: Exported API in a module root that belongs under `internal/`.

- Check: Domain/infra/transport placed per the standard app layout.

### keep-go-package

Keep a Go package small: past 10 non-test `.go` files, split it by responsibility into
subdirectories (`package-file-count`, default 10 in code; not counted: generated files, an ent
schema directory, `//go:build ignore` files, files named `_*` or `.*`, minority-package files,
and directories Go ignores).

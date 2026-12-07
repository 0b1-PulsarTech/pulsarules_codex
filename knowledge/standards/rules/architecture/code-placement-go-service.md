---
id: code-placement-go-service
name: Code placement - single-service Go repo
description: The go-service layout add-on for a repo with ONE deployable - thin cmd, root internal/ layers, database/ with atlas and sqlc, a tools/ module with golangci and depguard from the first commit, Taskfile default/ci gates with gen:verify, and commit sizing. Adds database, api and test to the base top-level set.
tags:
    - go
    - layout
    - service
linters:
    - depguard
analyzers:
    - arch-boundary
    - import-cycle
    - package-file-count
---

# Code placement - single-service Go repo

> The `go-service` layout: a repository that is a single-deployable service. It adds `database/`,
> `api/` and `test/` to the base top-level set of [[code-placement-go]] and fixes the root
> `internal/` shape, the tooling module and the CI gates. A multi-module repo uses the monorepo or
> inner-modules layouts instead.

Applies to: one Go service repository selected by the `go-service` code-layout profile in
`profiles.yaml` or by the `layout: go-service` key in `.pulsarules.yaml`. It composes with
[[code-placement-go]] and [[dependency-rule-go]]; it does not replace them.

{{define "when"}}
- Bootstrapping a new service repository or its first commit.
- Adding a top-level directory, a package under `internal/`, or a public client.
- Wiring golangci, depguard, the Taskfile, codegen or the test environment.
- Deciding where a package goes in a single-service repo.
{{end}}

{{define "must"}}
Precedence: under `go-service`, this rule's `internal/` tree wins over the app layout of
[[code-placement-go#executable-entry]] and [[code-placement-go#app-tree]]. `internal/domain/<capability>/` replaces the
`internal/domain/{entities,usecases}` paths used in [[dependency-rule-go]] and [[usecase-layout]],
and the rest of those rules is unchanged. Clause 8 below replaces the task names of [[build]], and
clause 7 replaces its `//go:build tools` allowance; its other clauses still apply.

1. Create a directory only when its first file lands. The tree is:
   `cmd/<bin>/` (thin main: flags, config load, `bootstrap.Run`, subcommands),
   `internal/bootstrap/` (typed config, DI per layer, run/lifecycle, the only driver switch),
   `internal/domain/<capability>/` (use cases and rules; `ports.go`, `errors.go`, `models.go`),
   `internal/infra/<role>/` (adapters: `<driver>repo`, clients, crypto),
   `internal/transport/<role>/` (listeners and servers: rest, grpc, wire protocols),
   `database/`, `pkg/<client>/`, `tools/`, `Taskfile.yml`, `Taskfile.build.yml`, and
   `api/proto/<svc>/<area>/v<n>/` when the service exposes gRPC. `internal/entities/` (small
   shared value types) and `test/internal/{fixtures,matchers,runners}/` (layered E2E) are
   optional; add them only when a second consumer needs them.
2. The root `internal/` holds everything non-API, and `cmd/<bin>/` stays thin. Capability names in
   `internal/domain/` are business nouns (`routing`, `access`, `provisioning`), never layer names
   (`services`, `usecases`, `handlers`).
3. `internal/domain/**` never imports `internal/infra`, `internal/transport`, drivers, or wire and
   transport libraries (net/http, database/sql, grpc, proto, pgx, sqlite). `internal/transport` and
   `internal/infra` depend on domain ports, never on each other; `internal/bootstrap` is the only
   package that imports all three.
4. Enforce clause 3 above with a depguard rule in the `tools/` golangci config from the first
   commit, plus a rule that `pkg/**` never imports `<module>/internal`. Use the single glob
   `**/internal/domain/**`. Never add the rule later "when the domain grows".
5. `database/` holds `atlas.hcl`, `schema.sql`, `migrations/`, `queries/`, `sqlc.yaml` and its own
   `Taskfile.yml`; sqlc output lands under `internal/infra` and never escapes it. `build/` then
   holds only Dockerfiles and scripts.
6. `pkg/<client>/` is the public client or SDK and never imports `internal/`. Its own `go.mod` is
   optional; add it only when a second consumer needs it, otherwise it lives in the root module.
7. `tools/` is its own module: `go.mod` pins every generator through `tool` directives (run with
   `go tool -modfile=../tools/go.mod <name>`) and `.golangci.yml` lives there. Never `go run
   pkg@version`, never a curl install, no `//go:build tools` file, and no lint config or tool
   versions in the main `go.mod`. Copy the golangci linter set from the org's reference repo;
   never relax a linter without the owner's explicit order.
8. `Taskfile.yml` includes `Taskfile.build.yml` as `main` and `database/Taskfile.yml` as
   `database`. `default` runs formatters, lint, test, build; `ci` runs check:formatters, lint,
   gen:verify, test, build. Build tasks: `install:deps`, `run:formatters`, `check:formatters`,
   `lint`, `vuln`, `test`, `test:integration`, `gen:code`, `gen:verify`, `build`, `run`, `image`.
9. `gen:verify` regenerates every generated artifact (sqlc, mockgen, proto, atlas hash) and fails if
   the tree changed.
10. Tests are colocated, layered as in [[integration-tests]]; tests that need a database use a real
    one (SQLite in a temp dir, or Postgres in tmpfs with `fsync=off`) behind
    `//go:build integration`, started by one script or Taskfile task.
11. Generated code goes in its own commit; a commit adds at most 900 non-generated lines and holds
    one logical change; the root commit follows [[commits]].
{{end}}

{{define "examples"}}
Clause 3 - the domain names a port; only `internal/bootstrap` imports all three layers.

Bad:

```go
// internal/domain/routing/route.go
package routing

import "example.test/acme/internal/infra/sqliterepo"

func Resolve(store *sqliterepo.Store, key string) (string, error) { return store.Find(key) }
```

Good:

```go
// internal/domain/routing/ports.go
package routing

type Store interface{ Find(key string) (string, error) }
```

```go
// internal/bootstrap/routing.go
package bootstrap

import (
	"example.test/acme/internal/domain/routing"
	"example.test/acme/internal/infra/sqliterepo"
)

func newRouting(store *sqliterepo.Store) routing.Store { return store }
```
{{end}}

{{define "forbidden"}}
- Layer-free top-level packages under `internal/` such as `engine` or `registry` that mix domain and
  driver code.
- A shared `utils`, `common` or `helpers` package.
- Lint config or tool versions inside the main `go.mod`.
- A depguard rule added after the first commit.
- Both `build/` and `database/` holding schema or migrations.
- `internal/domain` importing infra, transport or a driver; `pkg/` importing `internal/`.
{{end}}

{{define "validation"}}
- [ ] The tree matches rule 1 and no empty directory is committed.
- [ ] depguard for domain and for `pkg` is present and proven by a negative import during review.
- [ ] `task ci` runs formatters, lint, gen:verify, race tests and build, and is green.
- [ ] Generated code is in its own commit; no commit holds over 900 hand-written lines.
{{end}}

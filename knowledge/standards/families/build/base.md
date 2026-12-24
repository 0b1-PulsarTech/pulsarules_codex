---
family: build
languages: [go]
---

# Build & tooling family

## Applies to

Applies to: build, tooling, and code generation.

## Clauses

### cgo-free-default

Default build is `CGO_ENABLED=0` (no native SQLite via CGO; use a pure-Go driver if needed). Target
the newest stable Go the module pins.

- Forbidden: CGO unless explicitly required by a build tag.

- Check: Default build CGO-free; Go version pinned.

### taskfile-single-entrypoint

Taskfile is the single entrypoint: `task` (vet + tests), `task tools:fmt` (gofumpt + goimports +
golines), `task tools:lint` (golangci-lint), `task tools:vuln` (govulncheck), `task tools:mocks`
(regen colocated mocks), `task build:bin` (binaries), `task build:image` (container), plus `gen:*`
targets for sqlc/Atlas/seed. Per-directory Taskfiles are `includes:`-ed by the root.

- Forbidden: `go run` to launch a daemon - use the built binary.

- Forbidden: `task` targets that hide implicit network calls.

- Check: Taskfile covers fmt/lint/test/gen/build/image; per-dir Taskfiles included.

### build-tags

Build tags: `//go:build curl` (opt into a non-default TLS/HTTP backend), `//go:build tools`
(tools-only file), `//go:build integration` (integration tests, skipped by default `go test`).

- Check: Build tags used for opt-in features and integration tests.

### codegen-reproducible

Code generation is explicit and reproducible: sqlc -> generated query code; Atlas -> SQL
migration files (Atlas at build time; the runtime applier is an in-house migrator); mockgen ->
colocated `<file>_mock_test.go`; seed generators write idempotent SQL.

- Forbidden: Hand-edited generated code.

- Check: Code generation reproducible; generated code not hand-edited.

### one-golangci-config

One golangci-lint v2 config enables the enforceable subset (errcheck, govet, staticcheck, unused,
gosec, importas, interfacebloat, ireturn, modernize, nakedret, nestif, noctx,
prealloc, predeclared, sloglint, tagalign, unconvert, unparam, whitespace, wrapcheck, plus wsl,
nlreturn, mnd) with formatters gofumpt + goimports + golines. Tests are same-package so
`testpackage` is disabled. Repo-wide pre-existing lint debt is a separate cleanup - do not gate new
work on it; new code must be gofumpt + `ireturn` clean. Prefer an inline `//nolint:<linter>` on the
exact reported line/declaration over a global config exclusion; `ireturn` permits a `generic`-typed
return.

- Forbidden: Gating new work on pre-existing lint debt; a broad global lint exclusion where an inline `//nolint`
  on the reported line would do.

- Check: One golangci v2 config (enforceable subset + wsl/nlreturn/mnd + gofumpt/goimports/golines); new
  code gofumpt + `ireturn` clean; inline `//nolint` preferred over global excludes; pre-existing debt
  not gating new work.

### workspace-replace

Workspace: `go.work` declares no out-of-repo packages - fetch private modules via `GOPRIVATE` (env),
never a `go.work use` of an external path. Run the workspace in GOWORK-on mode (do not force
`GOWORK=off`). In a `go.work` workspace every sibling module a module imports needs a
`replace` in the importing module's own `go.mod`, otherwise `go mod tidy` writes a
pseudo-version (`go-mod-sibling-replace`). A `replace` in `go.work` does not count, by design,
and only a `go.work` at the repo root is read. A direct import is an error; a sibling reached
only through another module is a warning. Keep per-module `replace` directives in one grouped
`replace ( ... )` block per `go.mod` with clean `../` relative paths (tabs, not leading
spaces; never `./../`). `go work sync` needs the replaces, and a malformed `go.mod` silently
breaks GoLand/gopls symbol resolution.

- Forbidden: Forcing `GOWORK=off`; a `go.work use` of an out-of-repo path; scattered/duplicate `replace`
  directives or `go.mod` indented with leading spaces or `./../` paths.

- Forbidden: A workspace module importing a sibling with no `replace`.

- Check: `go.work` declares no out-of-repo packages (private via `GOPRIVATE`); GOWORK-on; one grouped
  `replace ( ... )` block per `go.mod` with tab-indented clean `../` paths.

### container-images

Container images are multi-stage, distroless-based, CGO-free; the Containerfile is at the repo
root; base images pinned by digest.

- Forbidden: `:latest` or unpinned base images.

- Check: Container multi-stage, distroless, digest-pinned; tools in `tools/go.mod`.

### tool-deps-in-tools-module

Tool dependencies come from a `tools/go.mod` (or `//go:build tools` file); no build-time
`curl | sh` downloads.

- Forbidden: Build-time downloads of binaries (`curl | sh`); tools not in `tools/go.mod`.

### enforced-by-analyzer

A rule this knowledge base ships is a suggestion, not a guardrail, until an analyzer enforces it
(see [[skill-authoring]]). `internal/analyzer/delegation/golangcilint` runs golangci-lint against
a target project using that project's own discovered config, so a linter enabled only in this
repo's `.golangci.yml` never governs a consumer. The delegation runner forces a small baseline
via `-E` on every delegated run - `paralleltest`, `tparallel`, `thelper`,
`forcetypeassert`, `nilerr` - on top of whatever the target's own config already enables
(`golangci-lint run -E foo` adds `foo`, it does not replace the config's enabled set; verified
against golangci-lint v2.12.2). The forcing has one hole: a target that names a forced linter
under `linters.disable` wins over `-E`, and the run then reports zero findings for it with no
indication the guard was switched off (verified on v2.12.2 under both `default: standard` and
`default: all`). Merely omitting the linter from an `enable:` list does not do this - `-E` still
adds it. So the baseline is forced against silence, not against a consumer who explicitly opted
out; the delegation runner reads the target's config and warns when it finds a forced linter
disabled. This is how the testing rule's `t.Parallel()`/`t.Helper()` obligations become
machine-checked in every consumer, not just here.
`nolintlint` is not forced: the `nolint-reason` analyzer enforces that a `//nolint` names its
linter, is never `nolint:all`, and carries a reason after a second `//`. It also reports a
`//nolint` naming a linter the project's golangci config does not have or leaves off. It does not
report a `//nolint` on an enabled linter that hides no finding, which `nolintlint` did.
The `complexity` analyzer owns the cyclomatic and line
limits, so `cyclop` and `funlen` are not forced or recommended either.
`bodyclose` and `sqlclosecheck` are recommended, not forced: forcing them can flood a legacy
project that never ran them, and a gate that floods is a gate people switch off. `revive` is
recommended with its `defer` rule and the `loop` argument, which is what catches the
defer-inside-a-loop clause in `[[safety]]`. It cannot be forced: `-E` enables a linter but its
settings come from the target's own config, and `defer` is not in revive's defaults, so forcing
revive would list a guard that catches nothing. Enable it locally to get that clause enforced.
If revive is enabled, disable its `exported` and `package-comments` rules; likewise staticcheck
ST1000 and ST1020-ST1022: they demand the doc comments [[comments]] forbids.

- Forbidden: A bare, `nolint:all` or reasonless `//nolint`, or one naming a linter that is not
  enabled.

- Check: The golangci-lint delegation runner forces `paralleltest`, `tparallel`,
  `thelper`, `forcetypeassert`, `nilerr` via `-E` on every target project, and warns when the
  target's own config disables one of them (the one case `-E` loses); `bodyclose` and
  `sqlclosecheck` are documented as recommended, not forced.

### go-mod-minor-version

A `go.mod` carries the minor version only (`go 1.N`, never `go 1.N.P`) and no `toolchain`
line; upgrade the installed Go instead of pinning one (`go-mod-version`). `go mod tidy` and
`go get` may rewrite the `go` line to a patch version or add a `toolchain` line; after
running them restore `go 1.N` and drop the `toolchain` line.

- Forbidden: A `go 1.N.P` patch version or a `toolchain` line in a `go.mod`.

### build-tag-coverage

Every custom build tag in the tree is compiled, vetted and tested by the gate: a file behind
`//go:build integration` that no gate run sets the tag for is dead code
(`build-tag-coverage`, once the `tags` param lists the gate's tags). The `exempt` param lists
tags never meant to build; it defaults to `tools`, the `//go:build tools` idiom.

### git-init-explicit-branch

A test that runs `git init` and later names a branch passes `-b` or `--initial-branch` instead of
taking the machine's `init.defaultBranch` (`git-init-without-branch`; CI git defaults to
`master`). `git init --bare` and `commit -m init` are not flagged.

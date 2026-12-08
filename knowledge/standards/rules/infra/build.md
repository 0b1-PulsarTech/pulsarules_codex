---
id: build
name: Build & tooling
description: CGO-free default build; Taskfile entrypoints for fmt/lint/test/gen; reproducible codegen; container images pinned by digest; no go run for daemons.
references:
    - golangci-lint
    - taskfile
    - govulncheck
tags:
    - go
    - build
dependencies:
    - code-placement
analyzers:
    - go-mod-version
    - go-mod-sibling-replace
    - nolint-reason
    - suppression-expiry
    - build-tag-coverage
    - git-init-without-branch
enforced_by:
    "6": [go-mod-sibling-replace]
    "9": [nolint-reason]
    "10": [go-mod-version]
    "11": [build-tag-coverage]
    "12": [git-init-without-branch]
linters:
    - golangci-lint
    - govulncheck
---

# Build & tooling

> CGO-free default build; build tags for opt-in features; Taskfile entrypoints for fmt/lint/test/
> gen; code generation (sqlc, Atlas, mockgen, seed) is explicit and reproducible; container base
> images pinned by digest; no `go run` to launch daemons; no `curl | sh` build-time downloads.

Applies to: build, tooling, and code generation.

{{define "when"}}
- Adding or changing a Taskfile target, linter config, or build tag.
- Running code generation (sqlc, Atlas, mockgen, seed).
- Building a binary or container image.
- Adding a tool dependency.
{{end}}

{{define "must"}}
1. Default build is `CGO_ENABLED=0` (no native SQLite via CGO; use a pure-Go driver if needed). Target
   the newest stable Go the module pins.
2. Taskfile is the single entrypoint: `task` (vet + tests), `task tools:fmt` (gofumpt + goimports +
   golines), `task tools:lint` (golangci-lint), `task tools:vuln` (govulncheck), `task tools:mocks`
   (regen colocated mocks), `task build:bin` (binaries), `task build:image` (container), plus `gen:*`
   targets for sqlc/Atlas/seed. Per-directory Taskfiles are `includes:`-ed by the root.
3. Build tags: `//go:build curl` (opt into a non-default TLS/HTTP backend), `//go:build tools`
   (tools-only file), `//go:build integration` (integration tests, skipped by default `go test`).
4. Code generation is explicit and reproducible: sqlc -> generated query code; Atlas -> SQL
   migration files (Atlas at build time; the runtime applier is an in-house migrator); mockgen ->
   colocated `<file>_mock_test.go`; seed generators write idempotent SQL.
5. One golangci-lint v2 config enables the enforceable subset (errcheck, govet, staticcheck, unused,
   cyclop, funlen, gosec, importas, interfacebloat, ireturn, modernize, nakedret, nestif, noctx,
   prealloc, predeclared, sloglint, tagalign, unconvert, unparam, whitespace, wrapcheck, plus wsl,
   nlreturn, mnd) with formatters gofumpt + goimports + golines. Tests are same-package so
   `testpackage` is disabled. Repo-wide pre-existing lint debt is a separate cleanup - do not gate new
   work on it; new code must be gofumpt + `ireturn` clean. Prefer an inline `//nolint:<linter>` on the
   exact reported line/declaration over a global config exclusion; `ireturn` permits a `generic`-typed
   return.
6. Workspace: `go.work` declares no out-of-repo packages - fetch private modules via `GOPRIVATE` (env),
   never a `go.work use` of an external path. Run the workspace in GOWORK-on mode (do not force
   `GOWORK=off`). In a `go.work` workspace every sibling module a module imports needs a
   `replace` in the importing module's own `go.mod`, otherwise `go mod tidy` writes a
   pseudo-version (`go-mod-sibling-replace`). A `replace` in `go.work` does not count, by design,
   and only a `go.work` at the repo root is read. A direct import is an error; a sibling reached
   only through another module is a warning. Keep per-module `replace` directives in one grouped
   `replace ( ... )` block per `go.mod` with clean `../` relative paths (tabs, not leading
   spaces; never `./../`). `go work sync` needs the replaces, and a malformed `go.mod` silently
   breaks GoLand/gopls symbol resolution.
7. Container images are multi-stage, distroless-based, CGO-free; the Containerfile is at the repo
   root; base images pinned by digest.
8. Tool dependencies come from a `tools/go.mod` (or `//go:build tools` file); no build-time
   `curl | sh` downloads.
9. A rule this knowledge base ships is a suggestion, not a guardrail, until an analyzer enforces it
   (see [[skill-authoring]]). `internal/analyzer/delegation/golangcilint` runs golangci-lint against
   a target project using that project's own discovered config, so a linter enabled only in this
   repo's `.golangci.yml` never governs a consumer. The delegation runner forces a small baseline
   via `-E` on every delegated run - `nolintlint`, `paralleltest`, `tparallel`, `thelper`,
   `forcetypeassert`, `nilerr` - on top of whatever the target's own config already enables
   (`golangci-lint run -E foo` adds `foo`, it does not replace the config's enabled set; verified
   against golangci-lint v2.12.2). The forcing has one hole: a target that names a forced linter
   under `linters.disable` wins over `-E`, and the run then reports zero findings for it with no
   indication the guard was switched off (verified on v2.12.2 under both `default: standard` and
   `default: all`). Merely omitting the linter from an `enable:` list does not do this - `-E` still
   adds it. So the baseline is forced against silence, not against a consumer who explicitly opted
   out; the delegation runner reads the target's config and warns when it finds a forced linter
   disabled. This is how `nolintlint` catches unused and malformed `//nolint` directives and how
   the testing rule's `t.Parallel()`/`t.Helper()` obligations become machine-checked in every
   consumer, not just here.
   `nolintlint`'s own `require-explanation`/`require-specific` settings cannot be forced through
   `-E`, so the `nolint-reason` analyzer enforces the same obligation in every consumer: a
   `//nolint` names its linter, is never `nolint:all`, and carries a reason after a second `//`.
   `bodyclose` and `sqlclosecheck` are recommended, not forced: forcing them can flood a legacy
   project that never ran them, and a gate that floods is a gate people switch off. `revive` is
   recommended with its `defer` rule and the `loop` argument, which is what catches the
   defer-inside-a-loop clause in `[[safety]]`. It cannot be forced: `-E` enables a linter but its
   settings come from the target's own config, and `defer` is not in revive's defaults, so forcing
   revive would list a guard that catches nothing. Enable it locally to get that clause enforced.
   If revive is enabled, disable its `exported` and `package-comments` rules; likewise staticcheck
   ST1000 and ST1020-ST1022: they demand the doc comments [[comments]] forbids.
10. A `go.mod` carries the minor version only (`go 1.N`, never `go 1.N.P`) and no `toolchain`
    line; upgrade the installed Go instead of pinning one (`go-mod-version`). `go mod tidy` and
    `go get` may rewrite the `go` line to a patch version or add a `toolchain` line; after
    running them restore `go 1.N` and drop the `toolchain` line.
11. Every custom build tag in the tree is compiled, vetted and tested by the gate: a file behind
    `//go:build integration` that no gate run sets the tag for is dead code
    (`build-tag-coverage`, once the `tags` param lists the gate's tags). The `exempt` param lists
    tags never meant to build; it defaults to `tools`, the `//go:build tools` idiom.

    ```go
    // Bad: no gate run passes -tags integration, so this file is never compiled.
    //go:build integration

    package store
    ```

    ```yaml
    # Good: the gate runs `go test -tags integration ./...` and the config says so.
    analyzers:
      build-tag-coverage:
        params:
          tags: [integration]
    ```
12. A test that runs `git init` and later names a branch passes `-b` or `--initial-branch` instead of
    taking the machine's `init.defaultBranch` (`git-init-without-branch`; CI git defaults to
    `master`). `git init --bare` and `commit -m init` are not flagged.

    ```go
    // Bad: the branch name depends on the machine's git config.
    func initRepo(dir string) error {
        return exec.Command("git", "-C", dir, "init", "-q").Run()
    }
    ```

    ```go
    // Good: the branch is explicit.
    func initRepo(dir string) error {
        return exec.Command("git", "-C", dir, "init", "-q", "-b", "main").Run()
    }
    ```
{{end}}

{{define "examples"}}
Clause 3 - a build tag keeps the integration tests out of the default `go test`, and the dev tools
live in their own `tools/` module.

```go
//go:build integration

package thingrepo

import "testing"

func TestRepoInsert(t *testing.T) {
	t.Parallel()
}
```

```text
// tools/go.mod
module example.test/acme/tools

tool github.com/golangci/golangci-lint/v2/cmd/golangci-lint
```
{{end}}

{{define "forbidden"}}
- `go run` to launch a daemon - use the built binary.
- `task` targets that hide implicit network calls.
- Build-time downloads of binaries (`curl | sh`); tools not in `tools/go.mod`.
- CGO unless explicitly required by a build tag.
- Forcing `GOWORK=off`; a `go.work use` of an out-of-repo path; scattered/duplicate `replace`
  directives or `go.mod` indented with leading spaces or `./../` paths.
- Gating new work on pre-existing lint debt; a broad global lint exclusion where an inline `//nolint`
  on the reported line would do.
- `:latest` or unpinned base images; hand-edited generated code.
- A `go 1.N.P` patch version or a `toolchain` line in a `go.mod`; a workspace module importing a
  sibling with no `replace`; a bare, `nolint:all` or reasonless `//nolint`.
{{end}}

{{define "validation"}}
- [ ] Default build CGO-free; Go version pinned.
- [ ] Taskfile covers fmt/lint/test/gen/build/image; per-dir Taskfiles included.
- [ ] Build tags used for opt-in features and integration tests.
- [ ] Code generation reproducible; generated code not hand-edited.
- [ ] One golangci v2 config (enforceable subset + wsl/nlreturn/mnd + gofumpt/goimports/golines); new
  code gofumpt + `ireturn` clean; inline `//nolint` preferred over global excludes; pre-existing debt
  not gating new work.
- [ ] `go.work` declares no out-of-repo packages (private via `GOPRIVATE`); GOWORK-on; one grouped
  `replace ( ... )` block per `go.mod` with tab-indented clean `../` paths.
- [ ] Container multi-stage, distroless, digest-pinned; tools in `tools/go.mod`.
- [ ] The golangci-lint delegation runner forces `nolintlint`, `paralleltest`, `tparallel`,
  `thelper`, `forcetypeassert`, `nilerr` via `-E` on every target project, and warns when the
  target's own config disables one of them (the one case `-E` loses); `bodyclose` and
  `sqlclosecheck` are documented as recommended, not forced.
{{end}}

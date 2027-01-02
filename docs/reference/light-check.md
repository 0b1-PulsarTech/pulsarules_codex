# Light check

The check to run after each slice. It runs the analyzers, lints the Go packages the branch changed
and compiles the Go code the change can break, tests included. It runs no test and no delegated
command.

```sh
pulsarules_cli governance --project . --scope changed
```

## Reading the result

| Exit | Meaning | What to do |
| --- | --- | --- |
| 0 | nothing of error severity, and the whole change was checked | read the warnings; `governance: no findings` is the clean run |
| 1 | a finding of error severity, or a delegated tool missing with `--require-tools` | fix it |
| 2 | part of the change was not checked, or the command was misused, as with a `--base` that names no commit | run the complement below, or fix the command |

An error wins over an unchecked part, so a run with both exits 1. Each part left out is one
`governance: not checked: ...` line. Code that does not compile is a `golangci-lint/typecheck`
error in every scope, and `--changed-lines`, a baseline or a generated file header never hides it.

`governance: judging N commit(s) since REF (sha) and the worktree` says which commits were read.

To list the reminder findings a normal run keeps quiet, run the full sweep with `--reminders`:

```sh
pulsarules_cli governance --project . --scope full --all-files --reminders
```

A reminder never fails the run. `preset: strict` also lists them outside `--scope commit`,
`--scope history` and `--pre-push`; the gate shows them under the step without failing it.

### Complement for exit 2

| `not checked:` line | Run |
| --- | --- |
| `the commits of this branch: no trunk was found ...` | the same command with `--base REV`, REV being where the branch started; in a shallow clone, `git fetch --unshallow` first |
| `the lint of changed files outside --module: FILES` | the same command with one more `--module DIR` per module of those files |
| `the lint and the compile check of changed files outside --module: FILES` | the same: with every changed file outside `--module`, nothing was compiled either |
| `the lint of packages with no changed file, after a change to: FILE` | `pulsarules_cli governance --project . --scope full` |
| `changed files no build on this platform reads: FILES` | for `//go:build windows` or `x_windows.go`, `GOOS=windows go vet PKG`; for `//go:build a && b`, `go vet -tags a,b PKG`; for `//go:build ignore`, `go vet FILE` |
| `Go files outside any module: FILES` | `go vet FILE`, or add the missing `go.mod` |
| `the Go lint: no linter was found` | the same command with `vxc` or `golangci-lint` on `PATH` |
| `N files could not be read: FILES: REASON`, or `N LANGUAGE files could not be read: REASON` | fix the reason, such as a file mode or a parser that was killed, and run the same command again; no other scope helps |
| `the changed files: git status failed` | run `git status`, fix what it reports, and run the same command again |
| `whether DIR (PATTERNS) compiles: REASON` | `go vet PATTERNS` in DIR, with `go` on `PATH`; it was missing or ran past 5 minutes |

A file behind one tag, such as `//go:build integration`, needs no complement: the check already runs
`go vet -tags integration` on it. Its lint rows show up only if the linter config sets the tag, as
in the full run.

## What it judges

- Files: what `git status` lists plus what the branch committed since its base, the nearest merge
  base with the `HEAD`, `main`, `master` or `develop` of `origin`, or with a local branch of those
  last three names.
- `--base REV` names the base by hand: a stacked branch, a trunk with another name, or `HEAD` to
  judge only the uncommitted files.
- With no base, as in a repository with no such trunk or a shallow clone cut before the branch
  point, only `git status` is judged and the commits are named as not checked.
- Analyzers: every one with scope `commit` or `changed` in [analyzers.md](analyzers.md).
- Go lint: vxc, or golangci-lint where vxc is missing or cannot honor the config, on the changed
  packages, one call per package, or one for the module past 8 packages.
- Compile check: `go vet -buildtag` over every module of the `go.work`, once a changed file is
  inside `--module`, so a break shows up in any caller, test or embedded file, however far. Without
  a `go.work` it takes the modules that hold a changed file and the ones that `replace` them with a
  local path. It runs once more, with `-tags T` beside the tags of `GOFLAGS`, over the packages that
  hold a file behind a tag `T`. It stands in for `go build` because it reads the tests as well and
  links no binary.
- A module missing from `go.work` is checked with `GOWORK=off`. With no `go.work` at the project
  root, so is a nested module, unless the `go.work` above the project (in a parent directory, or
  named by `GOWORK`) lists it.

vxc 0.6.1 always loads a directory with everything below it. A change in the root package of a
module therefore costs the time of that module.

## Where vxc is found

The minimum version is vxc 0.6.0, because an older one calls a used `//nolint:ireturn` unused and
that row becomes a false `nolintlint` finding.

`PULSARULES_VXC` when set, else `vxc` on `PATH`. With `--scope changed` only, the search goes on to
`$GOBIN`, `$GOPATH/bin` and `~/go/bin`, so a shell without `~/go/bin` on its `PATH` still lints; the
full run and the gate read `PATH` alone. When vxc is in none of them:

- `golangci-lint` on `PATH` lints the same packages instead, with no notice.
- With neither, the lint is named as not checked and the exit code is 2.
- A `PULSARULES_VXC` that names no binary is an error finding.
- With `PULSARULES_LINTER=vxc` a missing vxc is an error finding, never a silent switch.

## Command per repository

| Repository | Command |
| --- | --- |
| Go with one module | `pulsarules_cli governance --project . --scope changed` |
| Go with `go.work`, quick | `pulsarules_cli governance --project . --scope changed --module DIR`, with `--module` repeated for every touched module in the same command |
| Go with `go.work`, touched modules not known | `pulsarules_cli governance --project . --scope changed` |
| Go with nested modules and no root `go.mod` | `pulsarules_cli governance --project . --scope changed` |
| Dart, TypeScript or Svelte | `pulsarules_cli governance --project . --scope changed` (analyzers only) |

`--module` narrows the lint and the analyzers. The compile check still covers the whole `go.work`,
unless every changed file is outside `--module`: then it does not run and the exit code is 2.
`--changed-lines` keeps only the findings on lines the branch changed, compile errors aside.
`--new-findings` compares with the merge base instead: it hides what the changed files already had
there, and costs a second run when there is something to compare ([gate.md](gate.md#governance-scope)).

## Measured

One changed file, 2026-12-23, on a machine shared with other sessions; time is first run / second
run, and memory is the largest process. The first two rows include the compile check. The others
predate it, so a `changed` run of a Go tree costs a little more there.

| Tree | Command | Time | Memory | Packages vxc received |
| --- | --- | --- | --- | --- |
| Go, `go.work`, 39 modules | `changed --module` | 29 s / 4.7 s | 439 MB, then 137 MB | 1 |
| same | `changed` | 13 s / 7.2 s | 437 MB | 1 |
| same | `full --module` | 4.4 s / 0.6 s | 206 MB | 1 module |
| same | `full` | 63 s | 468 MB | 39 modules |
| Go, one module | `changed` | 3.6 s / 1.8 s | 188 MB | 1 |
| same, a branch with 5 changed packages | `changed` | 29 s / 3.1 s | 402 MB | 5 |
| same | `full` | 8.7 s | 260 MB | 1 module |
| Dart and Svelte | `changed` | 23 s / 3.0 s | 264 MB | none |

The first run after a large change fills the vxc and Go build caches. A second run on the same content reuses it.

## Left for the final run

Even an exit 0 does not cover these:

- lint rows that appear in a package the branch did not touch;
- tests, and an error only the linker reports;
- everything `dart analyze`, `svelte-check` and biome report;
- any lint or compile check in the hooks and under `--all-files`, which run neither.

Then run:

- `pulsarules_cli governance --project . --scope full`: lint of every module, nested ones
  included, the delegated commands and `branch-name`.
- `go build`, `go vet`, `go test`, `-race` and the integration tests; the Dart and web test suites.
- `pulsarules_cli gate --scope full`, which runs all of it, described in [gate.md](gate.md).

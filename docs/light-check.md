# Light check

The check to run after each slice. It runs the analyzers and lints the Go packages the branch
changed plus the ones that import them. It runs no test and no delegated command, and its compile
check is the one the linter makes while loading a package.

```sh
pulsarules_cli governance --project . --scope changed
```

## Reading the result

| Output | Meaning | Exit |
| --- | --- | --- |
| `governance: no findings` | everything the check covers is clean | 0 |
| `governance: incomplete, nothing found in the part that was checked` | something changed that the check could not cover | 0 |
| a `typecheck` finding | the code does not compile; always an error | 1 |
| any other finding | its own severity decides; vxc rows are warnings | 1 for an error, else 0 |

Only the first line means clean. Each part left out is printed as `governance: not checked: ...`
with the reason. A compile error is an error in every scope, and neither `--changed-lines` nor a
generated file header hides it. A type error in a test file counts too.

`governance: judging N commit(s) since REF (sha) and the worktree` says which commits were read.

## What it judges

- Files: what `git status` lists plus what the branch committed since its base, the nearest merge
  base with the `HEAD`, `main`, `master` or `develop` of `origin`, or with a local branch of those
  last three names.
- `--base REV` names the base by hand: a stacked branch, a trunk with another name, or `HEAD` to
  judge only the uncommitted files.
- With no base, as in a repository with no such trunk or a shallow clone cut before the branch
  point, only `git status` is judged and the commits are named as not checked.
- Analyzers: every one with scope `commit` or `changed` in [analyzers.md](analyzers.md).
- Go lint: vxc, or golangci-lint where vxc is missing or cannot honor the config, one call per
  package, or one for the module past 8 packages. Direct importers are loaded in every module, so
  a removed or renamed symbol shows up in its callers. They report compile errors only; lint rows
  of a package the branch did not touch are dropped.
- A changed `go.mod` or `go.sum` loads its whole module.
- A module missing from `go.work`, or nested with no `go.work`, is linted with `GOWORK=off`.

vxc 0.5.1 always loads a directory with everything below it. A change in the root package of a
module therefore costs the time of that module.

## Where vxc is found

`PULSARULES_VXC` when set, else `vxc` on `PATH`. With `--scope changed` only, the search goes on to
`$GOBIN`, `$GOPATH/bin` and `~/go/bin`, so a shell without `~/go/bin` on its `PATH` still lints; the
full run and the gate read `PATH` alone. When vxc is in none of them:

- `golangci-lint` on `PATH` lints the same packages instead, with no notice.
- With neither, the result is `incomplete` and the exit code 0. `--require-tools` makes it fail.
- With `PULSARULES_LINTER=vxc` a missing vxc is an error finding, never a silent switch.

## Command per repository

| Repository | Command |
| --- | --- |
| Go with one module | `pulsarules_cli governance --project . --scope changed` |
| Go with `go.work`, quick | `pulsarules_cli governance --project . --scope changed --module DIR`, with `--module` repeated for every touched module in the same command |
| Go with `go.work`, callers in other modules too | `pulsarules_cli governance --project . --scope changed` |
| Go with nested modules and no root `go.mod` | `pulsarules_cli governance --project . --scope changed` |
| Dart, TypeScript or Svelte | `pulsarules_cli governance --project . --scope changed` (analyzers only) |

With `--module`, a changed file or an importer in another module is named as not checked, never
compiled. `--changed-lines` keeps only the findings on lines the branch changed, compile errors
aside.

## Measured

One changed file, 2026-12-23, on a machine shared with other sessions; time is first run / second
run, and memory is the largest process. The first two rows were measured with importers included.
The others predate them, so a `changed` run there costs more when the package has importers.

| Tree | Command | Time | Memory | Packages vxc received |
| --- | --- | --- | --- | --- |
| Go, `go.work`, 39 modules | `changed --module` | 5.0 s / 1.7 s | 193 MB | 1 |
| same | `changed` | 17 s / 6.0 s | 356 MB | 1 and its importers in other modules |
| same | `full --module` | 4.4 s / 0.6 s | 206 MB | 1 module |
| same | `full` | 63 s | 468 MB | 39 modules |
| Go, one module | `changed` | 3.6 s / 1.8 s | 188 MB | 1 |
| same, a branch with 5 changed packages | `changed` | 29 s / 3.1 s | 402 MB | 5 |
| same | `full` | 8.7 s | 260 MB | 1 module |
| Dart and Svelte | `changed` | 23 s / 3.0 s | 264 MB | none |

The first run after a large change fills the vxc cache. A second run on the same content reuses it.

## Left for the final run

The check names the first group when it meets it; the second it cannot see.

- Named: files behind build tags the lint config does not set, such as `integration`; importers
  outside `--module`; the untouched packages after a change to `go.work`, the linter config or,
  in a `go.work`, a `go.mod`; the importers of a removed module.
- Not seen: a package that breaks through an importer in between; a changed file that is not Go,
  such as an embedded one; lint rows that appear in an untouched package; everything `dart analyze`,
  `svelte-check` and biome report. The hooks and `--all-files` run no linter at all.

Then run:

- `pulsarules_cli governance --project . --scope full`: lint of every module, the delegated
  commands and `branch-name`. With no `go.work` it lints only the module at the root: in a
  nested one run `GOWORK=off vxc lint ./...` by hand, since no flag reaches it.
- `go build`, `go vet`, `go test`, `-race` and the integration tests; the Dart and web test suites.
- `pulsarules_cli gate`, which runs all of it, described in [gate.md](gate.md).

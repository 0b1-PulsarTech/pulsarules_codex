# Light check

The check to run after each slice. It runs the analyzers and lints the Go packages that hold a
changed file, and it runs no test, no build step and no delegated command.

```sh
pulsarules_cli governance --project . --scope changed
```

A clean run prints `governance: no findings`. Do not trust the exit code alone: it is 1 only for a
finding of error severity, and vxc rows, a compile error (`typecheck`) included, are warnings.

## What it judges

- Files: what `git status` lists plus what the branch committed since its base, the nearest merge
  base with `origin/HEAD`, `origin/main`, `origin/master`, `main` or `master`. On the trunk itself,
  or in a repository with no trunk of those names, only `git status` counts.
- Analyzers: every one with scope `commit` or `changed` in [analyzers.md](analyzers.md).
- Go lint: vxc, or golangci-lint where vxc is missing or cannot honor the config, one call per
  changed package. Findings of other packages are dropped.

vxc 0.5.1 always loads a directory with everything below it. A change in the root package of a
module therefore costs the time of that module, never of the other modules of a `go.work`.
A package whose files are all behind build tags, such as `integration`, is reported as not run.

## Where vxc is found

`PULSARULES_VXC` when set, else `vxc` on `PATH`, else `$GOBIN`, `$GOPATH/bin` or `~/go/bin`, so a
shell without `~/go/bin` on its `PATH` still lints. When vxc is in none of them:

- `golangci-lint` on `PATH` lints the same packages instead, with no notice.
- With neither, the lint is skipped, the run still exits 0 and the last line says
  `golangci-lint (binary not found)`. `--require-tools` turns that into a failure.
- With `PULSARULES_LINTER=vxc` a missing vxc is an error finding, never a silent switch.

## Command per repository

| Repository | Command |
| --- | --- |
| Go with `go.work` | `pulsarules_cli governance --project . --scope changed --module DIR`, one `--module` per touched module |
| Go with one module | `pulsarules_cli governance --project . --scope changed` |
| Dart, TypeScript or Svelte | `pulsarules_cli governance --project . --scope changed` (analyzers only; `dart analyze`, `svelte-check` and biome lint stay for the full run) |

`--module` is optional: without it the cross-file analyzers read the whole workspace, which costs
the time shown below. `--changed-lines` keeps only the findings on lines the branch changed.

## Measured

One changed file, 2026-12-23, on a machine shared with other sessions; time is first run / second
run, and memory is the largest process. Lines marked "full" are the same tree with `--scope full`.

| Tree | Command | Time | Memory | Packages vxc received |
| --- | --- | --- | --- | --- |
| Go, `go.work`, 39 modules | `changed --module` | 1.1 s / 1.2 s | 50 MB | 1 |
| same | `changed` | 25 s / 10 s | 347 MB | 1 |
| same | `full --module` | 4.4 s / 0.6 s | 206 MB | 1 module |
| same | `full` | 63 s | 468 MB | 39 modules |
| Go, one module | `changed` | 3.6 s / 1.8 s | 188 MB | 1 |
| same, a branch with 5 changed packages | `changed` | 29 s / 3.1 s | 402 MB | 5 |
| same | `full` | 8.7 s | 260 MB | 1 module |
| Dart and Svelte | `changed` | 23 s / 3.0 s | 264 MB | none |

The first run after a large change fills the vxc cache. A second run on the same content reuses it.

## Left for the final run

- `pulsarules_cli governance --project . --scope full`: lint of every module, the delegated
  commands and `branch-name`.
- `go build`, `go vet`, `go test`, `-race` and the integration tests; the Dart and web test suites.
- `pulsarules_cli gate`, which runs all of it, described in [gate.md](gate.md).

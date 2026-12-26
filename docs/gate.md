# Gate and merge

`pulsarules_cli gate` judges what a branch changed, and writes no git state.
`pulsarules_cli merge BRANCH` integrates it: backup refs, rebase, the same gate on the rebased
branch with governance over the whole repository and, only on a pass, a `--no-ff` merge and
optional worktree removal. `merge` is dry by default; neither command pushes.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | pass (for `merge`: merged) |
| 1 | a step failed, or an integration preflight refused, or a rebase conflicted |
| 2 | the gate could not judge: bad usage, unreadable config, a tool is missing, a step awaits trust, governance left part of the change unchecked |

## Steps

Steps run one at a time, in this order. A step is resolved per kind: an entry under `gate.steps`
wins, then `gate.runner` with a `gate.targets` map, then the per language default.

| Kind | Default |
| --- | --- |
| build | Go `go build ./...`, Dart `dart analyze`, TypeScript `tsgo --noEmit`, Python `compileall` |
| test | Go `go test -p N -json ./...`, Dart `dart test`, Python `pytest -q` |
| lint | Go `go-lint` for modules governance does not lint, and governance runs golangci-lint; the [delegated linters](#delegated-linters) (ruff, biome and others) run only under the full scope |
| governance | built in: this binary's `governance`, over the [governance scope](#governance-scope) |
| history | built in: `governance --scope history --range BASE..HEAD` |
| leak | built in: the `history-leak` findings of that run, with a scanned-line count |
| validate | built in with `gate.validate: on`, or `auto` when `PULSARULES_OVERLAYS` names an overlay; otherwise declare a `validate` step |

A root `go.work` gets one Go build step and one test step, naming every `use` directory. A root
`go.mod` that the workspace does not use keeps one step per module.

`go-lint` is skipped where the governance step already runs golangci-lint: every module a
`--scope full` run reaches, nested ones included (see `golangci-lint` in
[analyzers.md](analyzers.md)). Under `--scope changed` governance lints only the changed packages
of those modules. A module it leaves out, and every module when governance is disabled,
declared by the repository or left out by `--step`/`--skip`, gets its own step running `vxc lint`, or
`golangci-lint run` without vxc. It fails as unavailable when neither is installed.

A step `env` entry `GOFLAGS=...` adds to the flags already in force (the variable, else
`go env GOFLAGS`) instead of replacing them, so a machine `-trimpath` survives; a flag named by both
takes the step's value.

For Go workspaces, `governance --module DIR` limits the analyzers and
golangci-lint to module directories listed in the repository's `go.work`.
Repeat the flag or pass comma-separated directories; paths are relative to the
repository root and must stay inside it. Each file belongs to the deepest
listed module that contains it, so a nested module is analyzed only when
selected itself. Findings on files of unselected modules are dropped; findings
of repository-level checks on root files and commit-level checks of `--scope history` still apply.
`branch-name` does not run under `--module`: a module run is a fast gate inside a worktree, so the
branch name is judged only by the full gate and by `merge`.
`--baseline write` refuses `--module`, and an invalid module exits 2. Without
`--module`, governance keeps its normal whole-project behavior. For example:

```sh
pulsarules_cli governance --project . --scope history --range BASE..HEAD \
  --changed-lines --module services/api,libs/core --module tools/cli
```

The built-in steps run this same binary, so `go run ./cmd/pulsarules_cli gate` judges a branch with
the branch's own analyzers. A step from a versioned `.pulsarules.yaml` is arbitrary code: it needs
`pulsarules_cli trust` first, and an ungranted step reports UNTRUSTED and exits 2. Steps from the
private file in the git common dir or the user file need no grant.

The governance steps fail at `gate.governance.fail_on`, default `info`: any finding fails.
`--fail-on warning` (or `error`) raises the bar. A failed `go test` reruns only its failed packages
once (`gate.flake_reruns`); a pass on rerun is reported FLAKY and exits 0. Each step has a timeout
(`gate.timeout`, default 20m) and, on Linux with a systemd user manager, a memory cap
(`gate.memory_max`); the report says when the cap is not enforced.

## Governance scope

The built-in governance step judges what the command is for:

| Command | Runs | Judges |
| --- | --- | --- |
| `gate` | `governance --scope changed --base BASE --new-findings` | the files changed since `BASE`, the worktree included |
| `gate --scope full` | `governance --scope full --all-files` | the whole repository |
| `gate --stage release` | `governance --scope full --all-files` | the whole repository |
| `merge` | `governance --scope full --all-files` | the whole repository |

`--new-findings` judges the same files at the merge base too, in a temporary checkout under the
system temp dir that is removed at the end, and lists only what the branch added. A finding is old
when the merge base has the same check, file and message, on the same line of code wherever it
moved to, or on an edited line when the message is the same to the letter. A renamed file keeps its
old findings; code moved to another file does not. The size checks (`file-size`, `complexity` and
`package-file-count`) compare the size instead: over the limit since this branch is an error, over
it before and larger now is a warning that names the old size, and the rest is not listed. A check
the project lowered to `info` stays `info`. Code that does not compile is always listed. The
second run happens only when the first one finds something, and stderr says how many findings are
not listed. `--scope full` lists everything.

`BASE` is the start of `--range`, else the target branch. A changed run skips the checks that need
the whole repository, so `merge` can pass less than `gate` did, never more: `merge --scope changed`
is refused. `--scope` takes `changed` or `full` and is also refused where the config declares its
own governance step, which runs exactly as written. `history` and `leak` read the range under
either scope.

The report ends with `governance scope: changed|full` (`scope` in JSON), and `--print` shows
`scope changed (profile)` or `scope full (flag)` in its first line. Neither names a scope when no
built-in governance step runs.

A changed run can also meet a change it cannot judge, such as an edited `.golangci.yml`. The
governance step is then UNAVAILABLE, `not judged`, the gate exits 2, and `gate --scope full` judges
it.

### Delegated linters

A changed run does not run the delegated linters: ruff, biome, squawk, shellcheck, the other
external tools governance drives, and the commands under `delegated:` in the config. `gate` stays
light and says so: the report and `--print` carry one line,
`delegated linters left for merge or --scope full: ...` (`deferred_linters` in JSON), naming those
a full run would use in this repository. `merge` and `gate --scope full` run them.
[light-check.md](light-check.md) lists what else a changed run leaves out.

## Release stage

`pulsarules_cli gate --stage release` is the uncached run to make before a tag. Run it before each
tag, on the commit you are about to tag, by hand or from your release script (for example
`commit.sh FULL=1`). `--stage merge` is the default, and `merge` takes no `--stage`.

| Step | `merge` stage | `release` stage |
| --- | --- | --- |
| Go `go-test` from the profile | `go test -p N -json ./...` | adds `-race -count=1` |
| every other test, build and lint step | as planned | as planned |
| built-in governance under `gate` | `--scope changed` | `--scope full --all-files` |

The overrides still apply, and the stage adds its arguments after them. A `-race` the repository
already adds through `args` or `GOFLAGS` is not repeated, and a `-count` it sets is kept, since any
`-count` skips the test cache.

Only the profile's test step takes these arguments. A `go-test` the repository replaces with a
`kind` or a runner target, or adjusts with its own `run`, runs as written: it has to carry
`-race -count=1` itself, or be written as an [`args` adjustment](#add-arguments) instead. When it
does not, the report and `--print` name the step and the missing flags,
`stage lacks, step replaced by the repo: go-test -race -count=1` (`stage_lacks` in JSON), and the
verdict does not change. A flag counts wherever the command or the step's `GOFLAGS` spells it. One
that a task or script sets inside itself is not seen, so the line still shows.

A governance step the config declares also runs as written. `--scope changed` with `--stage release`
is refused.

The report names the stage, `stage: merge (profile)` or `stage: release (flag)`, and what it added,
`stage adds: go-test -race -count=1` (`stage`, `stage_origin` and `stage_args` in JSON). `--print`
names the stage only when `--stage` is given: it ends the first line with `stage release (flag)`,
prints the `stage adds:` line, and shows `flag (stage)` in the origin of each step the stage shaped.

## Overrides

The private file (`<git-common-dir>/pulsarules.yaml`) and the user file
(`pulsarules/pulsarules.yaml` under the user config directory) change the planned steps without
rewriting the plan. Run `gate --print` to see the result and the file behind each change.

A step id is the one `--print` shows: `go-build`, `dart-test`, `governance`, or a declared id. A step
planned once per root is named `<id>@<dir>`; the bare id covers every root, `id@dir` one of them.

### Replace a step

An entry with a `kind` is a whole step, and replaces the planned step of the same id:

```yaml
gate:
  steps:
    - id: go-test
      kind: test
      run: [go, test, -race, -json, ./...]
      decoder: go-test-json
```

It also drops what a lower layer adjusted on that id: the order is user, project, private.

### Adjust a step

An entry without a `kind` changes only the fields it gives; everything else stays as planned. It
takes `run`, `args`, `env`, `dir`, `decoder`, `timeout` and `optional: true`, and needs one of them.

```yaml
gate:
  steps:
    - id: go-test
      env: ["DATABASE_PORT=1"]
      timeout: 40m
```

Each file may name an id once under `steps`, to declare it or to adjust it; a file that declares `x`
may not also adjust `x@dir`. The user file applies first and the private file last, so the private
value wins where both set one. An adjustment grants nothing: a project step waiting for `trust` stays
UNTRUSTED. To clear a `decoder` or set `optional: false`, replace the step instead.

Some profile commands have exit codes that report SKIP, meaning nothing to run: 5 for `pytest` and
`go-lint`, 65 and 79 for `dart test`. A new `run` drops them, so any non-zero exit of it fails. It
also drops what the [release stage](#release-stage) would add.

The built-in steps (`governance`, `history`, `leak`, `validate`) take only `env` and `timeout`.

### Add arguments

`args` appends to the planned command without restating it. In the Go build and test profile steps
the arguments go before the package list; in any other command they go at the end. A step with no
command to run takes none.

```yaml
gate:
  steps:
    - id: go-test
      args: [-race, -count=1]
```

This turns `go test -p 4 -json ./...` into `go test -p 4 -json -race -count=1 ./...`. A step with a
`kind` takes no `args`; put them in its `run`.

### Disable a step

`disable` leaves a step in the plan as skipped, with the reason shown by the run and by `--print`.
The reason is required.

```yaml
gate:
  disable:
    - id: dart-test
      reason: the app tests need a device
```

Disabling `governance` leaves golangci-lint uncovered, so `go-lint` runs as its own step.

### Environment for every step

`gate.env` adds variables to every step that runs an external command; the built-in steps do not take
it.

```yaml
gate:
  env: ["GOFLAGS=-tags=grammar_subset", "DATABASE_PORT=1"]
```

For one variable the value of the last of these wins: the profile, `gate.env` of the user file, of
the private file, the `env` of a step you declared, an adjustment. `GOFLAGS` is not overwritten: the
flags add up, and a flag named twice takes the later value.

### What is refused

A name that matches no planned step is an error, never ignored. The gate exits 2 and lists the ids:

```text
unconfigured: gate.disable in the private file names no step "go-tset" (steps: go-build, go-test,
go-lint, governance, history, leak)
```

The user file speaks for every repository, so there a profile id such as `dart-test` may be absent
from the current one. `validate` and `leak` are accepted in both files even when not planned.

The tracked `.pulsarules.yaml` travels with a clone and may not loosen or redirect the gate: it
refuses `gate.disable`, `gate.env` and steps without a `kind`, as it already refuses `fail_on` and the
`leak` mode. Put them in the private or user file.

## Seeing the plan

`gate --print` and `merge --print` build the plan the run would build, print it, run nothing and
exit 0. `--format json` prints the same as one document. Each step shows its id, kind, status (with
the reason when it would not run), final command and origin. `merge --print` adds the integration
steps after the gate steps and skips the clean-tree checks.

The origin starts with where the step came from, then adds each setting that shaped its command or
status, named in parentheses, and the flag that left it out. An override adds `run`, `args`, `env`,
`dir`, `decoder`, `timeout`, `optional`, `disable` or `gate.env`.

| Origin | Meaning |
| --- | --- |
| `profile` | built in |
| `user` | `pulsarules/pulsarules.yaml` under the user config directory |
| `project` | the tracked `.pulsarules.yaml` |
| `private` | `<git-common-dir>/pulsarules.yaml` |
| `flag` | a command-line flag |

The printed `env` and command arguments go through the masker of the gate report. A value whose
name looks like a secret (`TOKEN`, `SECRET`, `PASS`, `SENHA`, `KEY`, `AUTH`, `CREDENTIAL`, `DSN`,
`PAT`, `AWS_*`) and the password of a `scheme://user:password@host` URL print as `[redacted]`. A
secret written any other way, such as a header argument, prints as written. The `env` shown is the
step's own: the `GOFLAGS` already in force are added when the step runs.

## Merge

`merge` needs the branch worktree on BRANCH and clean, and the target branch checked out and clean;
it checks both before anything runs. Without `--apply` (or with `--dry-run`) it prints the gate steps
and the integration steps and writes nothing; `--apply` together with `--dry-run` exits 2. With
`--apply` it writes the backups, rebases, runs the gate on the rebased branch and merges only on a
pass. A failed or unjudged gate exits 1 or 2 and leaves the branch rebased and unmerged, with its
backup refs.
The default message is `:volcano: Merge branch '{branch}'`; `gate.merge.message` changes it
(`{branch}`, `{target}`, `{count}`). `gate.merge.strategy: merge` skips the rebase. The worktree is
removed after the merge unless `gate.merge.remove_worktree: false` or `--keep-worktree`. Backups
live at `refs/pulsarules/backup/<branch>/<short-oid>` and `refs/pulsarules/backup/<target>/<short-oid>`.

## Replacing a hand-written merge script

A repository that merged with a script (rebase, vet each commit, race tests, lint, governance, a
leak scan, `--no-ff`) declares the same checks in its private file, `<git-common-dir>/pulsarules.yaml`.
The file is yours and is never committed. This sample is for a Go repository with build tags:

```yaml
version: 1
gate:
  target: main
  parallel: 4
  memory_max: 8G
  flake_reruns: 1
  leak: required
  governance:
    fail_on: info
    require_tools: true
  steps:
    - id: go-vet
      kind: build
      run: [go, vet, ./...]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,gotreesitter_no_copyleft"]
    - id: go-test
      kind: test
      run: [go, test, -race, -count=1, -p, "4", -json, ./...]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,gotreesitter_no_copyleft"]
      decoder: go-test-json
    - id: golangci-lint
      kind: lint
      run: [golangci-lint, run, --allow-parallel-runners, ./...]
    - id: validate
      kind: validate
      run: [go, run, ./cmd/pulsarules_cli, validate]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,gotreesitter_no_copyleft"]
  merge:
    message: ":volcano: Merge branch '{branch}'"
analyzers:
  history-leak:
    params:
      private_terms: [acme]
      detect: [home-path, ipv4]
      detect_exempt:
        - "**/testdata/**"
        - internal/analyzer/commit/historyleak/detect_test.go
        - internal/analyzer/commit/historyleak/detect_analyze_test.go
```

- `fail_on: info` makes any governance finding fail, as "no findings" did.
- `detect` turns on the home-path and IPv4 detectors; `detect_exempt` lists the files whose
  fixtures name such paths on purpose. Put real terms in `private_terms` of that same file.
- With `-p 4` the race tests run four packages at once; the step is killed past `gate.timeout`.
- The `go-vet` build step runs once on the branch tip, not once per commit.
- Run `go run -tags ... ./cmd/pulsarules_cli gate` and `... merge BRANCH` to judge a branch with its
  own code; a stale installed binary would judge it with the old analyzers.

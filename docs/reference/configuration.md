# Configuration

A project tunes governance with an optional `.pulsarules.yaml` at its root:

```yaml
version: 1                  # required; 1 is the only value
preset: recommended         # recommended | strict | minimal
layout: go-service          # go-base | go-service; unset keeps top-level-dirs idle
policy:                     # each key optional; an unset key changes nothing
  commit_gate: every-commit     # every-commit | final-tree
  generated_code: own-commit    # own-commit | ci
  tag_move: never               # never | unconsumed
errors: {result_form: positional}   # positional | named
mcp: {tracker: true}        # add the tracker MCP server to .mcp.json on install
                            # optional: tracker_server, tracker_url_env, tracker_token_env
include_generated: false
skip_dirs: [vendor]         # directory basenames
tests: ["**/fixtures/**"]   # extra globs that count as test files
analyzers:                  # keyed by analyzer id
  file-size:
    severity: warning       # error | warning | info | reminder
    params: {max_lines: 220}
  doc-comment: {enabled: false}
overrides:                  # per-path settings
  - files: ["internal/gen/**"]
    analyzers:
      file-size: {params: {max_lines: 600}}
      import-groups/path: {enabled: false}
delegated:                  # see delegated-commands.md
  - id: dart-analyze
    format: dart-analyze-json
    run: [dart, analyze, --format=json]
languages: [go, dart]       # replaces language detection; names as in `--languages`
exclude_languages: [javascript]  # removed from whichever list won
language_depth: 3           # 1..5, how deep a marker file may sit
subagents:
  models:                   # model id per host and tier (fast | standard | deep)
    claude: {fast: sonnet}  # hosts: claude, antigravity; unset tiers keep the built-in model
hooks:
  pre-search:               # the search-steering hook
    mode: deny              # deny | nudge | off; default: go deny, dart nudge
    frequency: once-per-agent   # nudge only (deny ignores it): every-call | once-per-session |
                            # once-per-agent | once-per-turn
    subagents: true         # false lets subagents search freely
    languages:              # the steered languages; beats the shared mode
      dart: {mode: nudge}
  steering:                 # how hard the hooks push the language-server tools
    level: aggressive       # aggressive | misuse | off; unset keeps the per-language defaults
                            # aggressive: a symbol search is blocked deny_count times, then a reminder
                            #   follows; edit checks and capability denies block too
                            # misuse: a search only nudges, never blocks; edit checks and
                            #   capability denies still block once
                            # off: every steering row is silent
    remind_after_calls: 3   # 1..50, repeat a blocked intent's reminder after this many calls
    remind_after_minutes: 5 # 1..120, or after this long, whichever comes first
    deny_count: 2           # 1..10, search attempts denied per agent before one passes
```

## What each key means

- Precedence, lowest first: built-in defaults, the preset (`--preset`, else the highest layer
  that names one, else `recommended`), the layers below, the command line flags, then
  `overrides`.
- `recommended` changes nothing. `strict` lowers the `complexity` limits to 10, 50 function lines
  and 4 parameters. `minimal` turns off the architecture analyzers, golangci-lint and most AST and
  comment checks, and limits `single-letter-name` to upper-case declaration names.
- `analyzers.<id>.severity` and an override's `severity` take `error`, `warning`, `info` or
  `reminder`. A `reminder` rule is never judged: a normal `governance` or gate run stays silent
  about it, while `--reminders` or `preset: strict` (outside `--scope commit`, `--scope history`
  and `--pre-push`) lists its findings and passes. The edit hook says one once per session and agent for its rule,
  file and function. `fail_on` and `min_severity` take only `error`, `warning` or `info`;
  `stale-doc` keeps its own reminder and still shows in every gate.
  Raising a reminder rule changes what it reports in every run: `loose-dict` at `warning` lists its
  fields, named types and interface methods too, many of them open on purpose, so trim `shapes` in
  the same entry (`shapes: [none]` keeps the signatures alone).
- `layout` names the Go repository shape. It sets the `top-level-dirs` allowed set (`go-base`:
  cmd, internal, pkg, build, tools, docs; `go-service` adds database, api, test) and exempts
  `dbgen` directories up to `internal/<a>/<b>/dbgen` from `package-file-count`; deeper ones are
  not exempt. It is applied after the preset and before the file's `analyzers`, so an explicit
  param there wins, and an explicit `exempt` list replaces the layout's wholesale. A layout turns
  `top-level-dirs` on even under `preset: minimal`; `enabled: false` in `analyzers` turns it off.
  With no `layout`, nothing is
  flagged. `install` reads it too: when `--layout` is not given it applies the install profile
  of the same name, plus the `strict` profile when `preset: strict`, if those profiles exist.
- `subagents.models` replaces the model a subagent tier renders as, per host. Only `claude`
  (built in: fast `haiku`, standard `sonnet`, deep `opus`) and `antigravity` (`flash`, `pro`,
  `pro`) write a `model:` key; codex, opencode and cursor do not, so they are not accepted keys.
  An unset tier keeps the built-in model, ids are trimmed and may be any non-empty string, and an
  unknown host or tier, or an empty id, is an error. A higher layer wins tier by tier (private,
  then project, then the user config, then the built-in). A global install reads the user config.
- `policy` records how a repository departs from the commit and release defaults. Only
  `generated_code` changes an analyzer today: `own-commit` keeps flagging a commit that mixes
  generated and hand-written code (`commit-size`, `allow_mixed_generated` false), `ci` expects CI to
  regenerate, so `generated-in-git` flags any staged or ranged generated file (a generated header or
  a `generated` glob; Atlas migrations are source and are not judged) and `commit-size` stops
  reporting mixing. The other two keys are validated and stored, and inform the commits and
  git-history skills; nothing enforces them. `commit_gate`: `every-commit` means each commit builds
  and passes tests, `final-tree` means only the final tree has to. `tag_move`: `never` means a
  consumed tag never moves, `unconsumed` means a tag nobody has consumed yet may be moved with the
  owner's confirmation.
- `hooks.guards` turns each guard on (`deny`) or off (`off`): `env-read` is on by default,
  `read-only-git`, `publish` and `subagent-model` are off. The [hooks page](hooks.md#guards) says what each one refuses.
- `errors.result_form` picks the result shape the `dart-errors`, `ts-errors` and `py-errors` skills
  ask for. `positional` (the default, the Go `(T, error)` parity) is a tuple or record with the
  error last; `named` is the `{value, error}` record, object or frozen dataclass for every result.
  `install` applies the `errors-named` profile when it is `named`, so the installed skills state
  the named form; no analyzer judges the result form. An unknown value is a config error.
- Without `--config`, three files are layered, each merged key by key over the one before:
  a user file, `<user-config-dir>/pulsarules/pulsarules.yaml` (`$XDG_CONFIG_HOME` or
  `~/.config` on Linux), then the project's `.pulsarules.yaml`, then a private file,
  `<git-common-dir>/pulsarules.yaml`. All three are optional and take the same keys. The user
  file holds your own defaults for every project; the private file is never committed and is
  shared by every worktree.
- A layer above wins: scalars and `analyzers` fields take the higher value, `tests` and
  `skip_dirs` are joined, `overrides` are appended, and a `delegated` entry with the same `id`
  replaces the lower one. Disabling an analyzer in a layer also drops the `overrides` of the
  layers below it for that analyzer. What the user file switches off never invalidates an
  override that enables the analyzer for some paths. `--config PATH` reads that one file and
  nothing else.
- `languages` replaces detection with a whole list, `exclude_languages` then removes names from
  whichever list won, and `language_depth` bounds the marker search; when no marker decides, source
  extensions and a deeper `go.mod` or `go.work` still count. The private file wins
  `languages` and `language_depth`; `exclude_languages` is joined across layers. Under
  `hooks.pre-search`, a key in a higher layer wins field by field and `languages` entries merge by
  language. `frequency` applies only to nudge; deny fires on every matching search. The three
  language keys are not allowed in the user config (`~/.config/pulsarules`), only in the project
  file and the private `.git` file. An empty `languages` list is an error: omit the key to use
  detection. Names must already be lower case, as listed by `--languages`. Binaries older than these
  keys reject them as unknown, so do not write them into a file an older binary reads.
- Override globs are relative to the project root; `*` stays inside one segment and `**` spans
  segments. An override can turn an analyzer off or change its severity for a path, but cannot
  enable one the project disabled. Per-path params exist for `file-size` (`max_lines`,
  `error_lines`), `complexity` (`max_complexity`, `max_func_lines`, `max_params`) and
  `field-chain-compare` (`min_fields`); any other analyzer rejects them. A file that must keep a
  signature a third party dictates takes `complexity: {params: {max_params: 5}}` under an override
  naming that file; `lint-config-change` then reports an info, not a weakening. A new project-wide
  threshold above the value the file's preset sets (`max_params: 6` under `preset: strict`) is a
  weakening.
- Sub-ids such as `import-groups/path` or `golangci-lint/errcheck` work only inside `overrides`.
- A broken file is an error, never a silent default: an unknown key, analyzer, param or preset
  fails `governance` and both commit hooks, and the `Stop` hook reports it. So does a list param
  with an item that is not a string: quote numbers, as in `allowed_numbers: ["0", "24"]`.

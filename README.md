# pulsarules_codex

Engineering standards kept as Markdown, and one Go binary, `pulsarules_cli`, that puts them to
work. The binary embeds the standards and:

- renders them into AI agent skills and installs them into a project or your home directory, for
  Claude Code, Codex, Antigravity, opencode, Cursor, or any agent that reads a root `AGENTS.md`;
- installs hooks that remind the agent to load the skills a file needs, and git hooks that check
  each commit;
- runs the governance analyzers, which check a Go, Dart, TypeScript, JavaScript or Svelte project
  against the standards.

The standards live in `knowledge/standards/`: rules, patterns and workflows as Markdown with YAML
frontmatter, and one `skills.yaml` that composes them into skills. The binary embeds that tree with
`//go:embed` and renders skills on demand; nothing it derives is committed. With `--root DIR` the
commands read `DIR/knowledge` from disk instead, so an edited rule shows up without a rebuild.

## Install

Go 1.27 or newer is the only requirement. The binary needs no cgo and never runs Node.

```sh
go install -tags grammar_subset,grammar_subset_python,gotreesitter_no_copyleft \
  github.com/0b1-PulsarTech/pulsarules_codex/cmd/pulsarules_cli@latest
```

Without the tags, gotreesitter links about 120 extra grammar scanners, some GPL-3.0 or MPL-2.0,
which makes the binary larger and changes the license of a distributed binary.

From a checkout, `task build:bin` writes `build/bin/pulsarules_cli` with the same tags.

Then install the skills and hooks into a project, or globally:

```sh
pulsarules_cli install --project /path/to/project --all
pulsarules_cli install --global --all
pulsarules_cli install --project . --skills go-style,errors-logging,commits
```

- `--project PATH` writes into the project, under `PATH/.claude/` for the default target;
  `--global` writes for the user, under `~/.claude/` (or `$CLAUDE_CONFIG_DIR`). Give one of them,
  not both. A global install needs no project and no `.claude` directory to exist.
- Pick the skills with `--all` (every skill that fits the project languages), `--skills a,b,c` or
  `--router-only`. With none of them on a
  terminal, `install` shows a numbered list; without a terminal it fails. `project-router` and the
  `always_load` skills are always installed, and a skill pulls in the skills it composes.
- `--target claude|codex|antigravity|opencode|agents|cursor` is repeatable (default `claude`). The
  table below lists what each writes. `opencode`, `agents` and `cursor` are project only and refuse
  `--global`.
- `--languages go,dart` overrides the detected languages for that run only and is never written; to
  keep a choice, set `languages:` in `.pulsarules.yaml`. A reinstall prunes the skills of a language
  that no longer fits only when the set comes from `--languages` or `languages:`; a merely detected
  set (bounded by `language_depth`) keeps them and prints a hint. A global install never prunes. A legacy `.pulsarules-languages.json` is
  deleted by `install` and `uninstall`; when its non-empty list differs from what a plain install
  would detect, and `.pulsarules.yaml` sets no `languages:`, `install` prints
  `add to .pulsarules.yaml: languages: [...]` and edits no yaml. A global install belongs to no
  project, so it scans nothing and assumes every language unless `--languages` says otherwise. For
  each language whose command is on PATH, a project install wires its MCP server (`gopls mcp` for
  Go, `dart mcp-server` for Dart) and renders its navigation skill: `gopls-navigation` from
  `gopls mcp -instructions`, and `dart-navigation` from its template. `--no-mcp` skips both.
  Each installed subagent then preloads, as its `preload_roles` say, the navigation skill of every
  project language and, for the agents that write code, the style skill (`go-style`,
  `dart-style`); a global install preloads those of every language whose skill is installed.
- `--layout PROFILE` applies a profile from `knowledge/standards/profiles.yaml` (`monorepo`,
  `inner-modules`), which changes the rules some skills compose. `--interactive` asks for it.
- `--overlay NAME|DIR` (repeatable, or `PULSARULES_OVERLAYS=a,b`) adds a private knowledge overlay
  that lives outside every repository: `NAME` is a directory under
  `$XDG_CONFIG_HOME/pulsarules/overlays/`, and a `DIR` must be absolute and outside the project.
  An overlay holds `overlay.yaml` (`name`, `version: 1`, `env:` variable names only) and a
  `standards/` tree like the public one. Its ids must not collide with a public id, and its skills
  are chosen with `--skills` or `--all` like any other. Only markdown is rendered, nothing is copied
  from the overlay, the choice is never written to `.pulsarules.yaml`, and `install` warns by name
  about each `env:` variable that is unset. `validate --overlay` checks the merged result.

| Target | Skills | Also writes |
| --- | --- | --- |
| `claude` | `.claude/skills` | hooks in `.claude/settings.json`; MCP in Claude local scope (`.mcp.json` without `claude`) |
| `codex` | `.agents/skills` | `AGENTS.md`; `.codex/hooks.json`; MCP in `.codex/config.toml` |
| `antigravity` | `.agents/skills` (`~/.gemini/config/skills` global) | always-on rule `rules/pulsarules.md`; hooks in `hooks.json`; MCP in `mcp_config.json` |
| `opencode` | `.opencode/skills` | `AGENTS.md`; `opencode.json` (skills, MCP); a plugin |
| `agents` | none | `AGENTS.md` with the routing contract |
| `cursor` | `.cursor/rules/<id>.mdc`, one per skill | one small always-applied pointer rule |

- Under `--global` the `claude` target never writes the MCP servers: Claude rewrites its own user
  file, so `install` prints the `claude mcp add --scope user` command to run instead.
- The `codex` target, project or global, needs two steps in Codex after install: trust the
  project, and approve the hooks with `/hooks`. Its hooks use Codex's own dialect, and a
  `hooks.json` that is a symlink is left alone with a warning. The MCP servers go into one marked
  block of `config.toml`, which `uninstall` removes; a `[mcp_servers.<name>]` entry of your own,
  or a `config.toml` that is a symlink or has an unterminated block, is never replaced.
- A global `codex` install writes skills to `$HOME/.agents/skills` and the rest under
  `~/.codex` (or `$CODEX_HOME`), with `AGENTS.md` there too.
- The `antigravity` target writes under `.agents/` in a project and under `~/.gemini/config` with
  `--global`. Its routing pointer is its own rule file, so your `GEMINI.md` and `AGENTS.md` are
  never opened, and global MCP servers carry no `cwd`. A project `mcp_config.json` names this
  checkout and is kept out of git. A `mcp_config.json` that is not valid JSON, or an entry of your
  own, is never replaced. Hooks go in `hooks.json` under a `pulsarules` entry (session start, the
  pre-edit steer on `write_file` and `edit_file`, and the stop check) using Antigravity's own
  dialect. Post-edit findings are not wired: its PostToolUse answers only `{}`. `uninstall`
  restores a `hooks.json` of your own byte for byte.
- `AGENTS.md`, the Cursor rules and the Antigravity rule are owned files: each carries a hash of
  what `install` wrote. A file you edited is moved to `<name>.pulsarules-backup` before it is
  rewritten or removed, never lost, and a file `install` did not write is left alone.

Every step is idempotent: re-running `install` overwrites what it wrote and never duplicates a
settings entry. `uninstall` reverses it; with no `--target` it removes every layout it finds
(`--global`: `claude`, `codex` and `antigravity`), and `--keep-skills` keeps the rendered skills.

### Where ignore entries go

`--ignore-in auto|exclude|gitignore` (default `auto`) decides where `install` records what git must
not track. Inside a git work tree (a subdirectory or a linked worktree counts), `auto` and `exclude`
write the paths into the pulsarules block of `.git/info/exclude` and never create or append to a
committed `.gitignore`; nested ignore files under `.claude/`, `.codex/`, `.opencode/` and the skill
directories are not written either. `gitignore` writes `.gitignore` files as before, `auto` falls
back to it outside git, and `--global` always does. An install in exclude mode removes only the
lines `install` once put in a `.gitignore` (marked `# Installed by pulsarules_cli`), never yours,
and `uninstall` cleans both places. Generated paths inside a directory the repository allowlists
(for example `.claude/bin/` or a skill's `SKILL.md`) are listed one by one, and when the exclude
file cannot be written the run says so and uses `.gitignore` files instead.

### MCP servers

- The `claude` target registers `gopls` (Go) and `dart` (Dart) in Claude's local scope for the project
  (`claude mcp add-json --scope local`, stored in `~/.claude.json`, never in git). A same-named entry in
  the project `.mcp.json` wins and install warns; our entries an older install left there move to local
  scope. Install records what it wrote in `.claude/.pulsarules_mcp_local.json` at the repository top, with the
  projects that use each entry: only a recorded entry whose value is still what we wrote, and that no
  other project still uses, is ever replaced or removed; any other entry of the same name
  is yours, kept with a warning. A `claude` call that runs past 30 seconds is abandoned with a warning.
  Without the `claude` command the servers are written to `<project>/.mcp.json` instead.
- A Svelte project also gets `svelte-ls --stdio` behind `agent-lsp` (navigation and rename; its
  diagnostics are not trusted, so the check is `svelte-check --workspace . --output machine`) and a
  `svelte` server running `svelte-mcp` (documentation and `svelte-autofixer`), each only when its
  command is on PATH. `mcp: {servers: {svelte: {runtime: bun}}}` picks `svelte-ls-bun`; install
  warns when `$XDG_DATA_HOME/svelte-tools/VERSIONS` differs from the pins.
- Set `mcp: {tracker: true}` in `.pulsarules.yaml` to add a `tracker` server too, in local scope like
  the others (`.mcp.json` when `claude` is missing). It is
  `type: http`, `url: ${TRACKER_URL}/mcp`, header `Authorization: Bearer ${TRACKER_TOKEN}`: Claude Code
  expands both variables when it loads the file, so the address and the token are never written
  to disk. Export `TRACKER_URL` and `TRACKER_TOKEN` yourself. A `tracker` entry you already have is
  never replaced, and `uninstall` removes only the entries it recorded, and in `.mcp.json` an entry
  shaped like the one `install` writes, under any name. The tracker project is a per-call tool argument, so it is not part of the entry. The opt-in hooks that remind you to update
  an issue switch on when a project configures a server with that name. Codex and opencode do not
  get this entry; their MCP writers only know stdio servers.
- A tracker server registered under another name, or read from other variables, is configured with
  optional keys beside `tracker: true`: `tracker_server`, `tracker_url_env` and `tracker_token_env`
  (letters, digits and `_`; the server name also allows `-`). The entry, the install warning and
  the hook matcher `mcp__<name>__.*` then use those names. They may sit in the user or private
  config instead of the tracked file; a later layer overrides an earlier one. A custom name lands in
  `.claude/settings.json` (the hook matcher) and in `.mcp.json`. To keep it out of tracked files,
  use `--hooks-scope local` and keep `.mcp.json` untracked (the default exclude sink already does).

  ```yaml
  mcp:
    tracker: true
    tracker_server: acme-tracker       # default: tracker
    tracker_url_env: ACME_TRACKER_URL  # default: TRACKER_URL
    tracker_token_env: ACME_TRACKER_TOKEN  # default: TRACKER_TOKEN
  ```
- After a `claude` install, one stderr line per server warns when an installed skill uses an MCP
  server (it names `mcp__<server>__` tools, or it is `gopls-navigation`) that neither
  `.mcp.json` nor `~/.claude.json` (user or local scope) configures:
  `warning: skill <id> uses MCP server <name>, which this project does not configure`. It never
  fails the install, and it also runs under `--no-mcp`.
- `prune-user-mcp` lists user-scope servers in `~/.claude.json` (or
  `$CLAUDE_CONFIG_DIR/.claude.json`) that are bound to an IDE; they fail to connect whenever the IDE
  is closed. A server is IDE-bound when its name has a `goland`, `intellij`, `webstorm`, `pycharm`,
  `jetbrains` or `vscode` word (`reason=name-match`), or when its url is `localhost` or a loopback
  address on port 63342 or 64342 (`reason=ide-port`). It is dry by default and prints one line per
  candidate, the name and the reason only, never an entry's content, then `candidates=N`.
  `--keep a,b` leaves the named servers alone. `--apply` first copies the file to
  `~/.claude.json.pulsarules-backup-*` (unique name, mode 0600), then runs
  `claude mcp remove --scope user <name>` for each candidate, so Claude Code rewrites its own file.
  Without `claude` on `PATH` nothing changes: the commands are printed to run by hand and the exit
  code is 1; a failing remove is reported by name, the rest still run, and the exit code is 1.
  Passing `--apply` with `--dry-run`, or a stray argument, exits 2.
- `install` warns when `tracker` is enabled and its URL or token variable (`TRACKER_URL` and
  `TRACKER_TOKEN` by default) is unset, because the server would never connect.

### Hooks

`install` copies `skill-router-reminder.sh` to `.claude/hooks/` and merges its entries
(`SessionStart`, `PreToolUse`, `PostToolUse`, `UserPromptSubmit`, `SubagentStart`, `Stop`,
`SessionEnd`) into `settings.json`, or `settings.local.json` with `--hooks-scope local`. Existing
permissions and unrelated hooks are kept. The script runs `pulsarules_cli hook <mode>`, which
injects the routing contract at session start and reminds the agent once per routed file. The
`Stop` hook runs `governance --scope changed` and reports findings as context; it never blocks,
and stops waiting after 60 seconds. The `PreToolUse` search hook steers symbol searches to the
language's MCP server when one is configured: a Go search that names Go (type, glob or extension)
is denied with the exact tools to call and runs when repeated unchanged, a Dart one is a nudge;
plain text, log and doc files, pipe filters and paths outside the project are never touched.
`hooks.pre-search` in `.pulsarules.yaml` sets the mode per language.
`knowledge/templates/hooks/README.md` explains the design. `--no-hooks` skips the Claude and Codex
hooks and `--print-hooks` prints the block without writing it.

The `codex` target installs the same script under `.codex/hooks/` and wires the same events into
`.codex/hooks.json`, in Codex's hook dialect.
A global install writes the script, binary and log under the user directory (`~/.claude` or
`~/.codex`) and names the script by absolute path in the user settings. The hook finds skills in
the project's skills directory first, then the user's. When the project has its own install, the
global hook exits and lets the project hook run alone, so the agent is never reminded twice. A
global install skips the git hooks, which belong to a repository.

The git hooks are the gate. They go into the repository's shared hooks directory
(`git rev-parse --git-common-dir`), so every worktree gets them:

| Hook | Runs | Installed |
| --- | --- | --- |
| `commit-msg` | `commitlint` | by default |
| `pre-commit` | `governance --scope commit` | by default |
| `pre-push` | `governance --pre-push REMOTE` (the pushed commits) | with `--git-hooks commit-msg,pre-commit,pre-push` |

`--no-git-hooks` skips them. A hook gets no flags from the person committing, so two governance
flags are baked in at install time: `--typographic-severity error|warning|info` and
`--branch-extra-types a,b` (pre-push only).

The `pre-push` hook judges what is being pushed, not the worktree. git lists each ref on its stdin,
and for each one the hook runs at history scope over the commits the remote lacks: those reachable
from the pushed tip and from neither the remote's old commit nor any of its remote-tracking refs. So
merging or rebasing on the trunk, or stacking a branch on a published one, judges only the new
commits and the files they touch. A push to a URL reads the refs of the remote carrying that URL, or
of every remote when none does. A remote with nothing fetched gets every commit judged; `git fetch`
it first. `branch-name` judges the name of the pushed branch, and a delete is not judged.

Files are read at the pushed commit. When that commit is checked out and the worktree is clean, the
whole run happens in place. Otherwise a temporary checkout of it is judged, golangci-lint included,
with the worktree's linter config when the commit has none. The delegated commands and
`format-drift` do not run there, since they need the project's installed dependencies, and ignored or
generated files are absent, so a package that needs them does not compile; the hook says so. A push
killed midway can leave that checkout registered; `git worktree prune` drops it once its directory is
gone. A hook installed by an earlier version keeps judging the worktree until `install` runs again.

## GitHub Action

The repository root is a composite action. It installs pulsarules with `go install` at the given
version (with the grammar tags, no curl or shell installer) and runs `governance --all-files`.

```yaml
permissions:
  contents: read
  security-events: write # only for sarif: true

steps:
  - uses: actions/checkout@v7
  - uses: 0b1-PulsarTech/pulsarules_codex@main
    with:
      version: latest
      preset: recommended
      args: --scope full
      sarif: "true"
```

| Input | Default | Meaning |
|---|---|---|
| `version` | `latest` | module version for `go install` (tag, commit or `latest`) |
| `preset` | project config | `recommended`, `strict` or `minimal` |
| `args` | empty | extra `governance` arguments, split on spaces (for example `--range main..HEAD`) |
| `sarif` | `false` | write `pulsarules.sarif` and upload it with `github/codeql-action/upload-sarif` |
| `go-version` | `stable` | handed to `actions/setup-go` |
| `trust-project-commands` | `false` | run `pulsarules_cli trust --apply` first, so the project's delegated commands run; never for fork pull requests (see Trusting project commands) |

With `sarif: "true"` the run uses `governance --format sarif`, so findings appear as code-scanning
annotations on the pull request. The upload happens even when the gate fails, and the step then
fails with the gate's exit code. Pin the action to a commit SHA in your own workflow.

`pulsarules_cli governance --format sarif` is also usable alone: SARIF 2.1.0 goes to stdout, the
summary to stderr, and the exit codes do not change.

## Commands

| Command | Does |
| --- | --- |
| `install`, `uninstall` | install or remove skills, hooks and MCP wiring, as above |
| `generate [--out DIR]` | render every skill into `generated/skills/` (gitignored) |
| `validate` | check the knowledge base: frontmatter, unique ids, references, the router |
| `list [skills\|rules\|patterns\|workflows]` | print a catalog table |
| `package [--out FILE]` | zip every skill into `build/standards-skills.zip` |
| `commitlint [--msg MSG \| --file FILE] [--project DIR]` | check a commit message |
| `governance` | run the analyzers; exit 1 on any error finding, 2 when `--scope changed` could not check part of the change |
| `gate [--project DIR] [--stage merge\|release] [--range A..B] [--format text\|json] [--print] [--fail-on warning]` | judge a branch: build, test, governance, history and leak steps with one report; writes no git state; exit 0 pass, 1 fail, 2 could not judge; `--print` shows the plan and each step's origin and runs nothing; `--stage release` is the uncached, `-race` run to make before a tag |
| `merge BRANCH [--into REF] [--apply] [--dry-run] [--print] [--worktree DIR] [--keep-worktree]` | print the plan; with `--apply` back up, rebase, run the gate on the rebased BRANCH and on a pass `--no-ff` merge it; never pushes |
| `prune-user-mcp [--apply]` | show, then with `--apply` remove, IDE-bound user-scope MCP servers |
| `clean [--project DIR] [--apply] [--dry-run]` | report AI watermark characters; `--apply` removes some |
| `facts [--project DIR]` | print the resolved languages, module roots, MCP servers, skills and skip dirs; read-only |
| `corrections [--project DIR] [--since DATE] [--format text\|json] [--min-count N] [--threshold F] [--no-excerpts]` | mine the project's Claude Code transcripts for repeated corrections and suggest a rule or analyzer per cluster; read-only, the output contains user text unless `--no-excerpts` |
| `evals --artifact FILE [--scenario ID]` | grade an artifact against the skill scenarios |
| `hook <mode>` | the entry point the installed hook scripts call |
| `version` | print the version |

`pulsarules_cli --help` lists every flag. Flags go before a positional argument: parsing stops at
the first one.

`commitlint` checks the emoji, format, type, scope and body of a message; with `--project` it also
checks the emoji against recent history.

`governance` analyzes the files `git status` reports as changed, or every file git lists with
`--all-files`; `--scope changed` adds the files the branch committed since its trunk base, or since
`--base REV`.
`--scope commit` runs the fast static checks over staged files, `--scope changed` adds the architecture
analyzers and lints the Go packages that hold a changed file, and `--scope full` (the default) lints
every module and adds the delegated commands and `branch-name`. The fast per-slice form is in
[docs/reference/light-check.md](docs/reference/light-check.md). `--scope history` adds the analyzers that read a commit
range (`commit-size` per commit, `commit-order`); `--range a..b` picks the range, and a range git
cannot read is an error finding. Findings in generated files are dropped unless
`--include-generated` is given. The analyzers, their default severities and their params are listed
in [docs/reference/analyzers.md](docs/reference/analyzers.md).

`gate` and `merge` are described in [docs/reference/gate.md](docs/reference/gate.md), with a private config that
replaces a hand-written merge script: declared build, test and lint steps, `fail_on`, and the
`history-leak` home-path and IPv4 detectors with the fixture files exempt.

`clean` handles `.go` and `.md` files. It never rewrites inside a string literal or a fenced
block, where a character may be data; those are reported for a person to judge.

## Configuration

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
    severity: warning       # error | warning | info
    params: {max_lines: 220}
  doc-comment: {enabled: false}
overrides:                  # per-path settings
  - files: ["internal/gen/**"]
    analyzers:
      file-size: {params: {max_lines: 600}}
      import-groups/path: {enabled: false}
delegated:                  # see Delegated commands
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

- Precedence, lowest first: built-in defaults, the preset (`--preset`, else the highest layer
  that names one, else `recommended`), the layers below, the command line flags, then
  `overrides`.
- `recommended` changes nothing. `strict` lowers the `complexity` limits to 10, 50 function lines
  and 4 parameters. `minimal` turns off the architecture analyzers, golangci-lint and most AST and
  comment checks, and limits `single-letter-name` to upper-case declaration names.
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
  whichever list won, and `language_depth` bounds the marker search. The private file wins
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

## Languages

| Language | Extensions | Parser | Needs |
| --- | --- | --- | --- |
| Go | `.go` | `go/parser` | nothing |
| TypeScript, JavaScript | `.ts .tsx .mts .cts .js .jsx .mjs .cjs` | built in | nothing |
| Svelte | `.svelte` | built in | nothing |
| Dart | `.dart` | a helper compiled with `dart compile exe` | `dart` on PATH |

The syntax based analyzers (names, imports, function length, nesting, ...) need a parser; the text
analyzers run on every file. A file that does not parse gets one `<lang>-syntax/unparsed` warning
and no syntax checks. A language whose parser cannot run gets one `<lang>-syntax/unavailable`
info: without `dart` on PATH, only the Dart syntax checks are skipped.

- TypeScript, JavaScript and Svelte are parsed by a typescript-go fork linked into the binary,
  in a child process with per-file limits (256 MiB, 10 seconds, 1 MiB of source).
- The Dart helper is built once, which needs a populated pub cache or network, and is cached
  under the user cache directory. A failed build is not retried for 10 minutes.
- What the Dart, TypeScript, JavaScript, Svelte and Python parsers find in a file is kept in
  `pulsarules/summary` under the user cache directory, so `governance` parses only what changed. A
  new binary or an edited `tsconfig` or `pubspec` parses again. `PULSARULES_SUMMARY_CACHE=off`
  turns it off, and a number sets its ceiling in MiB (512 by default, oldest entries removed).
- Go files are parsed in batches, so only the syntax trees of one batch are held at a time. A
  batch takes 1/256 of the available memory, up to 4 MiB of source, and a directory is never
  split. `PULSARULES_PARSE_BATCH_BYTES` sets the size.
- Dart is checked by `control-flow` (`forbid_else` included), `magic-number` (Go, Dart, Python,
  TypeScript, JavaScript and Svelte), `forbidden-token` and
  `single-letter-name`, among others. `commit-move-purity` follows Dart, TypeScript, JavaScript and Python
  relative import rewrites, so moving a file and fixing its imports in one commit is not an edit.
- Test files are recognised per language (`_test.go`, `_test.dart` or `test/`, `.test.` or
  `.spec.`, ...) and get looser limits; the `tests` key adds globs.

## Delegated commands

A project can hand a check to its own tool and get the output back as findings. The formats are
`dart-analyze-json`, `ruff-check-json` (`ruff check --output-format=json`), `tsc-text`
(`tsc --noEmit --pretty false`, or the same flags on `tsgo`) and `svelte-check-machine-verbose`
(`svelte-check --output machine-verbose`), `biome-json` (`biome lint --reporter=json`),
`shellcheck-json1` (`shellcheck -f json1 <files>`), `sqruff-json` (`sqruff lint --format=json`),
`actionlint-json` (`actionlint -format '{{json .}}'`) and `sarif-2.1.0` (any SARIF 2.1.0 output); `dart-analyze-json` looks like:

```yaml
delegated:
  - id: dart-analyze            # unique; not a built-in analyzer id
    dir: apps/mobile            # optional; must stay inside the project
    format: dart-analyze-json
    rule: dart-style            # optional rule attached to the findings
    run: [dart, analyze, --format=json]
```

- A project with Python files and `ruff` on PATH gets `ruff check` by default, as findings
  `ruff/<code>`, with no entry. Its own `ruff-check-json` entry replaces it, and `analyzers.ruff.enabled: false`
  turns it off. The `strict` preset also adds `ruff` to the formatter-drift formatters.
- `run` is executed without a shell, and only once you grant it (see Trusting project commands).
- Delegated commands run only at full and history scope: a plain `governance` run, and the `pre-push`
  hook when the pushed commit is checked out in a clean worktree.
- A change to a `.ts` or `.tsx` file with `tsgo` on PATH runs `tsgo` by default in every
  directory holding a `tsconfig.json`, as findings `tsgo/<code>`. A `tsc-text` entry on that
  directory replaces it, a `svelte.config.*` beside it leaves it to svelte-check (tsgo cannot read
  `.svelte`), and `analyzers.tsgo.enabled: false` turns it off.
- A change to a `.ts`, `.tsx`, `.mts` or `.cts` file (not `.js` or `.svelte`) with `biome` on PATH
  runs `biome lint` by default in every directory holding a `biome.json` that has no `biome.json`
  in an ancestor directory (a nested config extending the root is covered by the root run), as
  findings `biome-lint/<rule>`. `noUnusedVariables` and `noUnusedImports` are skipped, since they misfire on Svelte template references. A SQL change with `sqruff` on PATH
  runs it in every directory holding a `.sqruff`, as `sqruff/<rule>`. A shell change with `shellcheck` on PATH
  runs it once over every listed `.sh` and `.bash` file, as `shellcheck/sc<code>`, and a YAML change
  in a repo with `.github/workflows/` files runs `actionlint` once at the root. Both are skipped
  without the tool, and a `delegated:` entry of the same format replaces the built-in.
  `hadolint` (every `Containerfile` and `Dockerfile*`), `tflint` (`*.tf` files or a `.tflint.hcl`,
  recursive from the root) and `zizmor` (`.github/workflows/`) run the same way over SARIF, as
  `hadolint/<code>`, `tflint/tflint_<rule>` and `zizmor/zizmor_<audit>`; only a `delegated:`
  entry running the same binary replaces one.
  A Nix change runs `deadnix` (as `deadnix/dead_code`) and `statix` (as `statix/<code>`) once at
  the root, and a SQL change with files under a `migrations` directory runs `squawk` over those
  files, as `squawk/<rule>` (hyphens turned into `_`; squawk reads Postgres only, so its parse
  errors are warnings). All three are skipped without the tool, and a `delegated:` entry of
  the same format replaces the built-in.
- `sarif-2.1.0` reads any tool that prints SARIF 2.1.0 (for example `bandit -f sarif`,
  `hadolint -f sarif`, `trivy ... --format sarif`, `semgrep --sarif`). Each `runs[].results[]` entry
  becomes `<id>/<rule>` (the rule id lowercased, other characters turned into `_`; the tool name is
  a prefix only when one output holds several tools). `level` maps `error` to error, `warning` (or
  no level, then the rule's default) to warning, and `note` or `none` to info. The first
  `physicalLocation` gives the path (relative, or `file://` made relative to the project) and
  `startLine`; the column is not kept. Results with `suppressions` or a `baselineState` of
  `unchanged` are skipped. Go linters that golangci-lint already runs (gosec, staticcheck, revive
  and the like) belong in golangci-lint, not in `sarif-2.1.0`, or each finding is reported twice.
- Two optional entry keys tune any format: `exits` lists the exit codes that mean "findings were
  found" (default: the format's own, `[1]` for `sarif-2.1.0`; any other non-zero exit is a
  `<id>/failed` finding), and `min_severity` (`info`, `warning` or `error`) drops findings below it.

  ```yaml
  delegated:
    - id: bandit
      format: sarif-2.1.0
      run: [bandit, -r, ., -f, sarif, -q]
      exits: [1]
      min_severity: warning
  ```
- Each run has a 5 minute timeout and a 32 MiB cap per output stream.
- Findings are `<id>/<code>` with the tool's severity, plus `<id>/unavailable` (the tool is
  missing, or `dart pub get` has not run), `<id>/config`, `<id>/timeout`, `<id>/failed` and
  `<id>/dropped` (diagnostics on paths outside the project). Tune them under `analyzers.<id>` or,
  for one code or path, in `overrides` with a sub-id such as `dart-analyze/unused_import`.

### Trusting project commands

A cloned repository never runs a command you have not read. The commands of the versioned
`.pulsarules.yaml`, and of a `--config` file inside the work tree, are skipped with one
`delegated-command/untrusted` warning until you grant them:

```sh
pulsarules_cli trust                   # dry: prints each command's exact argv
pulsarules_cli trust --apply           # records a sha256 of that command set
pulsarules_cli trust --config ci/governance.yaml --apply   # the file governance --config reads
```

- The grant lives in `<user config dir>/pulsarules/trusted-commands.json`, keyed by the git common
  dir, so every worktree of a repository shares it. Adding, removing or changing a command voids
  it. A record `--apply` cannot read is kept as `trusted-commands.json.bak`.
- The sha256 also covers every argument that names a regular file inside the work tree: editing
  `lint.sh` in `run: [sh, ./lint.sh]` voids the grant. What an interpreter, `make` or `go run`
  loads from there is not pinned, so review those files as well.
- Commands from the user config, the private `.git/pulsarules.yaml`, a `--config` file outside the
  work tree, and the built-in `ruff` and `tsgo` need no grant.
- Known limit: `.git/pulsarules.yaml` is trusted as yours, so a repository unpacked from a
  downloaded archive that ships a `.git` dir brings its own trusted commands, like `.git/hooks`.
- The GitHub Action skips project commands unless you set `trust-project-commands: true`, which
  runs `pulsarules_cli trust --apply` first. A pull request from a fork can then run any command
  it writes into `.pulsarules.yaml` with the job's token and secrets, so enable it only for
  workflows that never run fork pull requests.

## Credits and licences

This project is licensed under the MIT licence in `LICENSE`. The binary links these modules:

- `github.com/Zzzen/typescript-go`, a fork of `microsoft/typescript-go` (Apache-2.0): the
  TypeScript, JavaScript and Svelte parser.
- `github.com/go-json-experiment/json` (BSD-3-Clause).
- `github.com/wrapped-owls/goremy-di` (MIT): dependency injection.
- `golang.org/x/mod`, `golang.org/x/sync`, `golang.org/x/sys`, `golang.org/x/term` and
  `golang.org/x/text` (BSD-3-Clause).
- `gopkg.in/yaml.v3` (MIT and Apache-2.0).

`go version -m <binary>` prints the exact versions.

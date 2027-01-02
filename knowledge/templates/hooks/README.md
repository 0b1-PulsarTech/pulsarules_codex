<!-- Installed by pulsarules_cli; remove or edit this file to disable. -->

# Skill-router reminder hook: why it exists

> Keep this file with the hook. It explains a non-obvious mechanism; without the
> rationale a future maintainer will reasonably delete it as noise.

This file explains the mechanism one binary uses to reach two different hosts. Read
[Shared mechanism](#shared-mechanism-both-hosts) regardless of which host you work on, then jump to
just your host's section ([Claude Code](#claude-code) or [opencode](#opencode)), not both.

## The problem it solves

This repo's engineering contract is encoded as skills dispatched by the `project-router` skill.
In practice, autonomous skill activation is unreliable: the agent invokes `project-router`, sees the
dispatch table, but then skips straight to implementation without actually loading and applying
every matched skill at the moment it writes code. A skill description is only a suggestion the
model can ignore; nothing forces the decision.

Concrete failures that motivated this hook:

- Wrote unit tests without loading `integration-tests`: used a `now func() time.Time`
  clock-injection field instead of `testing/synctest`, and omitted `t.Parallel()` and the
  `testCases`/`testCase` naming convention.
- Loaded `code-minimalism` / `go-style` / `errors-logging` / `security` late or not at all:
  missed the full baseline pass.

## Shared mechanism (both hosts)

A hook fires deterministically; a description-based match does not. So instead of trusting the
model to self-route, a single Go binary (copied to `<host>/bin/` at install) emits reminder text at
each lifecycle moment. The binary is dispatched by mode (a host-neutral name), not by either
host's own hook-event vocabulary; each host's own wiring (see its section below) maps its
hook/trigger names onto these modes:

| Mode | When | What it injects |
| --- | --- | --- |
| `session-start` | once per session; and again after a `compact` (the payload `source` is `compact`, which first clears every marker of the session except the skill gate state, so a skill loaded before the compaction stays loaded) | The routing contract in two short lines: invoke `project-router`, load every skill it matches, apply them while writing (the router and its baseline skills hold the style, ASCII and test rules, so they are not restated); verify before commit. When the tracker is active it appends `tracker-start.txt`: the project tracks work in the tracker, call `get_briefing(since='last')` before starting. It also appends the same tool guide a subagent gets (see `subagent-start`), so the session knows which tool answers which question. Under the Claude dialect it then appends the rules digest: one line per Must clause of each installed skill that names `digest:` clauses in `skills.yaml`, one section per project language, within 7000 bytes of the 10,000-character hook limit, split across the languages (a section larger than its share is cut at a line, and its rest comes at `pre-edit`). Codex and opencode read the digest from `AGENTS.md`, Antigravity from its always-on rule, so it is not sent there; opencode is told apart by its `per_call` input. |
| `subagent-start` | every time a subagent starts, even under a session-start marker the parent already burned | The same routing contract, minus the commit/verify tail (a subagent never commits), and the short tool guide (at most about 12 lines, `steer-guide.txt.tmpl`): per language, the tools that find a symbol, list references and rename, and the diagnostics tool or command to run after an edit, built only from the servers wired for the project. A `ToolSearch select:` line is added only for a server without `alwaysLoad`. Absent when no steered server is configured, `hooks.steering.level` is `off` or `hooks.pre-search.subagents` is false. The rules digest follows, as at `session-start`. |
| `tool-calls` | every tool call (`PreToolUse`, matcher `.*`) | Nothing. It bumps the per-agent call counter that the block-then-remind rows read, so a reminder can follow "after N calls". It is a separate process per call, but it exits before it loads facts, config or the dispatcher, so it costs about 4 ms (the pre-search mode costs about 27 ms). It ignores the level, so a call under `off` is still counted. |
| `capability` | `PreToolUse`, matcher `mcp__<agent-lsp server>__.*` (Claude only) | Denies a tool the mcpserver capability table lists as unreliable for the language of the file (TypeScript and JavaScript `preview_edit`, Rust and Svelte also `get_diagnostics`), naming the table's fallback such as `tsgo --noEmit`. TypeScript and JavaScript `get_diagnostics`, and Python diagnostics and preview, are allowed. Blocks at `aggressive` and `misuse`; `off` silences it. |
| `refs-mark` | `PostToolUse` after a references or callers lookup (Claude only) | Nothing. It sets a session flag so a later signature change passes the `pre-edit` check. |
| `user-prompt` | every turn | It starts a new turn: it clears this session's per-turn markers (`edited`, `tracker-updated`, `tracker-stop`), so every attention reminder below can fire once in the new turn. When the tracker is active it also injects `tracker-sync.txt.tmpl`, one line telling the model to call `get_briefing(since='last')` for the project and act on new blockers, decisions and assigned items: on a prompt holding a `<cross-session-message` tag (with a second line: link a reported release, decision or blocker change in the same turn), and otherwise at most once per `hooks.tracker-sync.interval_minutes` (default 30) per session. The project is `hooks.tracker-sync.project`, else the project directory name. It makes no network call and reads no key. |
| `post-skill` | after the `Skill` tool (Claude Code only) | Nothing. It records `tool_input.skill` (a `<plugin>:` prefix dropped) as loaded for this agent of the session, which releases the skill gate for that skill (see "Skill gate" below). |
| `post-tracker` | after a tool of the tracker MCP server, `tracker` unless `mcp.tracker_server` renames it (Claude Code only) | Nothing. A tool name ending in `add_comment`, `create_issue`, `link_issues` or `update_issue` marks the turn `tracker-updated`. |
| `pre-ask` | before the `AskUserQuestion` tool, when the tracker is active (Claude Code only) | One line, once per session, never a deny: search tracker decisions (`kind=decision`) and similar issues before asking the owner. |
| `pre-edit` | first write to each file the router matches to a skill (per-file-path flag, then silent for that file; asks the same `Router.Routes` gate post-edit uses, not a separate hardcoded extension list) | Before that, an edit that renames a declaration (Go or an agent-lsp language) is denied once and points to the real rename tool (`go_rename_symbol`, `rename_symbol`), and an edit that changes a signature is denied once unless a references lookup came earlier in the session (`refs-mark`); the same edit repeated passes. Then a line on where this file's rules digest is: the session start, the project instructions for a host that reads `AGENTS.md`, or, for a section cut at session start, its rest, sent once per agent with the first edit of a file in that language (no line when no installed skill has a digest for the language), plus the minimalism decision ladder, the newest-stdlib names, the named-domain-type rule, the two-call-site rule, and the scope guard (the clauses no analyzer catches later, carried in substance rather than named as a bare pointer), at the exact write moment, once per distinct file. Under Claude Code the skill gate also runs here (see "Skill gate" below). |
| `pre-search` | a `Grep`, `Glob` or Bash search (`grep`, `rg`, `ag`, `git grep`, `find`) aimed at a steered language (Go, Dart, and every language `agent-lsp` serves: Python, TypeScript, JavaScript, Rust; never Svelte, which has no MCP server) whose MCP server is configured for the host (the server is found by its command, so a renamed server works); see "Pre-search steering" below | `hooks.steering.level` and `hooks.pre-search` pick the mode, `deny` for every language but Dart (`nudge`) by default. `deny` blocks the first `deny_count` searches (default 2) that name the language itself, per agent and language, and tells the agent which MCP tools to call and how many repeats are left; the next repeat proceeds, and a reminder follows after `remind_after_calls` calls or `remind_after_minutes` minutes. `nudge` adds the tool text as context. `misuse` turns every search into a nudge, `off` silences it. A `git commit` seen here also sets `edited`. Under Claude Code the skill gate also judges every Bash command here (see "Skill gate" below). |
| `post-edit` | after each Write/Edit (the checklist is deduped per session by content; the generic reminder is not) | For a file of a steered language it also names the real diagnostics tool or command from the mcpserver table (once per window, never hard-coded). A file-type-aware checklist of the skills to re-validate against the edited file's extension (only those actually installed; when none is, a generic reminder), with a verify line that names Go commands only for a `.go` file. It is also the one mode that writes a project file: it removes from the edited file the invisible markers no context can justify (zero-width characters, bidi controls, soft hyphens) and folds exotic spaces to a plain space, then names every removal in its output so the change is visible instead of silent. It refuses any path outside the project, a symlink, an extension other than `.go`/`.md`, anything under `testdata/`, a file over 1 MiB, or invalid UTF-8, and it never rewrites an em dash, an ellipsis or an invisible that may be load-bearing; those are reported by the `typographic-markers` and `text-markers` analyzers instead. For a `.dart`, `.ts`, `.tsx`, `.mts`, `.cts`, `.js`, `.jsx`, `.mjs`, `.cjs` or `.svelte` file (script blocks only) it also names the lines holding a `throw` (or a Dart `rethrow` or `Future.error(`, or a `Promise.reject(`) in code, as a best-effort reminder (it skips the comments and string and template literals the lexer sees; JSX text is not lexed, so a stray backtick or apostrophe in it can shift what counts as code; a `'` or `"` string ends at its line, and a comment or literal left open stops the search there), at most five lines then `and N more`, and reminds the agent to return a result instead; it names the `dart-errors` or `ts-errors` skill only when installed, and stays silent for the same file with the same lines on a re-edit. Last, it runs the fast static governance gate over that one file (the same session as `stop`, so enabled analyzers, skip dirs and generated files are honoured), plus a `gofmt` check for a `.go` file that is not under a skip dir (vendor, testdata, node_modules) and not generated, and adds only the findings on that file as a compact block, deduped per file by content. It skips every analyzer that reads the whole repository (`field-shape`, `flag-parameter`, `package-file-count`, `time-discipline`, `context-discipline`, `error-message-shape`, `cross-package-clone`, `type-name-collision`, `file-role`, `arch-boundary` and `import-cycle`); they still run at the end of the turn, and the static ones (`field-shape`, `flag-parameter`, `package-file-count`, `time-discipline`, `context-discipline` and `error-message-shape`) still run at commit. The same analysis also feeds `post-edit-reminder`, which says a finding of an analyzer configured at severity `reminder` once per session and agent for its rule, file and function, and only when the edited lines cover it: the notice names the line, the rule and the clean way, lists at most three and then `... and N more`, counts those found as said, and stays silent for later edits in that function, at the end of the turn and in the git hooks; a session end clears those marks. A host with no session id gets no reminder. opencode sends the edited text with the path, so it gets the edit reminder too. It is cut off after one second and then stays silent, as it does when clean; `hooks.post-edit-analysis.mode: off` disables it. |
| `stop` | end of every turn, only when a `ScopeChanged` governance run over the dirty tree produces findings (deduped by content) | The findings block, a checklist grouped by the changed file types, and the uncommitted change list (capped at 50 entries, then an `... and N more` line). Silent otherwise; it never asks for a commit (that is the operator's call). When the tracker is active, the turn edited or committed, and no recording tool ran (see `post-tracker`), `tracker-stop.txt` is added once per turn: record status and blocker links on the issues touched, and owner decisions as `kind=decision`. That reminder is skipped under the Codex dialect, where any Stop output blocks the turn, and while `stop_hook_active` is set. |
| `subagent-stop` | when a subagent finishes (Claude Code only; Codex has no such event), never while `stop_hook_active` is set | The compact `ScopeChanged` governance block for the subagent's work tree: the `cwd` of the payload when it is in this project's repository (a `cwd` in another repository, or none, falls back to the project dir), with the change set being the work tree against the nearest of its merge bases with the main checkout's HEAD and the default branch (`origin/HEAD`, `origin/main`, `origin/master`, `main`, `master`), so commits the agent made count and history it never touched does not; in the main checkout itself that base is HEAD. `hooks.subagent-stop.mode` is `report` (default: the findings come back as context and the subagent runs one more turn with that feedback), `deny` (an error finding returns `decision: block` with the findings, warnings stay context) or `off`. A run over 60 s is dropped silently. |
| `subagent-handback` | when a subagent calls the `SubagentHandback` tool (Claude Code only), only inside a subagent (the payload has `agent_id`) | The same review as `subagent-stop`, run before the report leaves the subagent, because since Claude Code 2.1.271 the report is returned through that tool before `SubagentStop` fires and later fixes would never reach the caller. It follows `hooks.subagent-stop.mode`: `deny` answers with a `permissionDecision` of `deny` carrying the findings when one is an error, `report` adds them as `additionalContext`. The same findings for the same agent pass through the second time, so an unfixable finding cannot trap the agent. |
| `session-end` | once when the session ends | Nothing; it cleans up the per-session marker files the other modes create. |

The binary reads four path environment variables (`PULSARULES_PROJECT_DIR`,
`PULSARULES_SKILLS_DIR`, `PULSARULES_MCP_CONFIG`, and `PULSARULES_LOG_PATH`), plus the optional
`PULSARULES_TRACKER_SERVER`, `PULSARULES_HOOK_DIALECT` and `PULSARULES_HOOK_PROFILE` (see
[Coordinator profile](#coordinator-profile)), and nothing else host-specific, so
`internal/hook`, `internal/logfile`, and `internal/cli` never hardcode a host's own skills or log
layout (`.claude/skills` vs `.opencode/skills`, `.claude/hook-execution.log` vs
`.opencode/hook-execution.log`). Each host's own wiring sets `PULSARULES_SKILLS_DIR` to its own
layout; without it, the `post-edit` checklist degrades to its generic, skill-list-free form
(`pre-search` reads the MCP servers, not the skills). Each host's own wiring likewise sets `PULSARULES_LOG_PATH` to its own
layout; without it (an older installed wrapper, or the binary run by hand), `--log-level` has
nowhere safe to write, so `internal/logfile` disables logging outright rather than guessing a location.

`PULSARULES_MCP_CONFIG` is a list of JSON files separated by the OS path-list separator. The tracker
attention is opt-in and active only when the tracker MCP server is configured (named exactly
`tracker`, or the name in `PULSARULES_TRACKER_SERVER`, which the script exports only when
`mcp.tracker_server` is set, for example `acme-tracker`): the
binary reads the top-level `mcpServers` keys of each existing file, plus
`projects[<PULSARULES_PROJECT_DIR>].mcpServers` (the `~/.claude.json` shape). A missing or malformed
file means "not configured" and never blocks. The Claude script exports `$CLAUDE_PROJECT_DIR/.mcp.json`
and the user config (`$CLAUDE_CONFIG_DIR/.claude.json`, or `~/.claude.json` when that is unset).
Codex and opencode export nothing, so the tracker stays inactive there.

### Coordinator profile

`PULSARULES_HOOK_PROFILE=coordinator` runs only the tracker rows, for a session that coordinates
work and never edits code (an Orca bot, for example). An unset variable is the full profile; an
unknown value falls back to it with one note on stderr. The profile keeps the session and turn
bookkeeping (`session-compact`, `session-end`, the `user-prompt` turn reset), `tracker-start`, the
`tracker-sync` rows and `tracker-ask`, and adds:

- `tracker-ask-bash`: the same ask line on a Bash call that runs `orca bot item set ... --ask`,
  sharing the once-per-session marker with `tracker-ask`.
- `owner-write` and `tracker-touched`: a Bash `orca bot item add|set|comment|done|cancel`,
  `orca bot reply` or `orca bot post`, and any tool of the tracker server, mark the turn
  `tracker-touched`. `decision-recorded`: an `add_comment` with `kind` `decision` marks the turn.
- `tracker-decision` at `stop`: once per turn, when the turn is `tracker-touched` and not
  `decision-recorded`, `tracker-decision.txt` asks to record any owner decision with
  `kind=decision`. Skipped under the Codex dialect and while `stop_hook_active` is set.

Nothing else runs: no contract or digest at session start, no skill rank, no pre-edit, pre-search
steering, skill gate, post-edit analysis, governance at `stop`, subagent review or loop guard.

The tracker server is a family in this profile. With `PULSARULES_TRACKER_SERVER=acme`, a configured
server named `acme-<project>` is the tracker when it is the only one of that shape, and `<project>`
is the project the sync line names (unless `hooks.tracker-sync.project` sets one). With none, a
server named exactly `acme` is the tracker and the sync line names no project; with several and no
`acme`, the first by name is the tracker and no project is named. The project directory name is
never used, since a coordinator directory is named after the bot, not the tracker project.

A global install sets it up with `install --global --coordinator-dir DIR --coordinator-tracker
NAME`: the script exports `PULSARULES_HOOK_PROFILE=coordinator` and
`PULSARULES_TRACKER_SERVER=NAME` when `$CLAUDE_PROJECT_DIR` is under `DIR`, and the `post-tracker`
matcher becomes `mcp__(<tracker>|NAME|NAME-[A-Za-z0-9_-]+)__.*`, so every server of the family
marks the turn. Another project keeps the full profile.

### Per-session and per-turn markers

State lives in marker files under the temp dir, one per session id: `skill-route-*` (once per
session), `skill-hook-*` (once per content), `skill-session-*`, `skill-turn-*` (`edited`,
`tracker-updated`, `tracker-stop`) and `skill-gate-*` (the skill gate's JSON state, one file per
agent of the session). `user-prompt` removes only the turn
markers; `session-end`, and a `session-start` whose `source` is `compact`, remove all of them.
`edited` is set by `post-edit` and by a Bash command containing `git commit` seen in `pre-search`.

The reminder text has a single source of truth. `contract.txt` and `contract-tail.txt` render through
`internal/skill/contract` for both `session-start` (contract plus tail) and `subagent-start` (contract
only, since a subagent never commits), so both hook variants and the AGENTS.md routing-contract
section all derive from the same asset instead of hand-maintained copies. `pre-edit.txt` and the
other mode texts work the same way: a single embedded template read by whichever host's wiring
calls that mode.

### Skill gate (Claude Code only)

A skill in `skills.yaml` may declare `load_before:` with path globs and command patterns. Before a
`Write`, `Edit` or `MultiEdit` (on `pre-edit`) and before a Bash call (on `pre-search`), the gate
finds the files the call writes (for Bash: `>`, `>>`, `N>`, `tee`, `sed -i`, a heredoc behind a
redirect, and the `cp`, `mv` or `install` destination) and the commands it runs (`git -C dir commit`
matches `git commit`), and holds the call until the bound skill is loaded. The deny reason names the
skill; `post-skill` releases it. The shipped table binds tests to `integration-tests`,
`dart-testing`, `ts-testing` and `py-testing`; migrations, schema and query files to
`database-persistence`; `bootstrap/` and `cmd/**/main.go` to `app-bootstrap`; presentation Svelte
components to `atomic-design`; `Containerfile*`, `*.containerfile`, `Dockerfile*`, Taskfiles and
golangci configs to `build`; `git commit` to `commits`; and `git rebase`, `reset`, `filter-branch`
and `cherry-pick` to `git-history`. `go run` generators are not followed.

Plain source has no upfront gate. Every edit, post-edit finding, deny and skill load is appended
as one JSON line to a per-agent, per-session event log (`skill-events-*`, beside the gate state):
the language, line count, rule id, skill and reason only, never file contents or command text. The
log is capped at 64 KiB and rotated once; `session-end` leaves it, so `pulsarules_cli hook-events
[--session ID] [--summary]` can count edits and lines per language, findings per rule, denies,
skill loads and the deny-to-load conversion.

For a language whose skill is not loaded, the next write is held when the log shows any of: the
same rule reported twice, `hooks.skill-gate.edits` edits (default 8), or `hooks.skill-gate.lines`
changed lines (default 150), with at least one finding. The skill is the one a finding names with
`skill: <id>`, or else the language's style skill (`go-style`, `dart-style`, `ts-style`,
`py-style`). The deny reason quotes the first finding, or the rule and trigger when the analysis
gave none.

When the edit or line trigger fires and the post-edit analysis ran past its one-second budget, the
hook starts a detached `pulsarules_cli hook async-check` child (two minutes at most) that runs the
governance check on the changed files and appends its findings to the log; the next `pre-edit`
reads them and holds the write.

The gate never holds an agent that cannot load a skill: a subagent whose definition under
`.claude/agents/` (project, then user) lists `tools` without `Skill`, or disallows it, passes, and
so does any agent type with no definition except the built-in `general-purpose`. A skill that is not
installed is never demanded. `hooks.skill-gate.mode` is `deny` (default), `warn` (the reason once
per skill as context) or `off`, and `hooks.skill-gate.skills.<id>.mode` overrides it per skill.
Codex, Antigravity and opencode (`per_call` input) have no gate: nothing there could release it.

### Failure-loop guard

A `PostToolUseFailure` row (`loop-failure`, mode `loop-guard`, Claude Code only) counts identical
failures per session and agent: the same tool, the same command or path and the same error text, with
colour codes, spacing and digit runs normalized so a changed timing does not hide a repeat. On the 3rd
repeat (`hooks.loop-guard.max_repeats`, default 3) it adds one short note telling the agent to stop
retrying the call unchanged; every later repeat only appends a `loop` event to the hook event log, and
each distinct loop gets one note, and each agent gets at most one per turn. A backstop adds one note when the running turn passes
`hooks.loop-guard.turn_percent` (default 250) of the session's median turn length, judged on the turn
start and end events the `user-prompt` and `stop` modes record, with at least 3 finished turns and
never under 2 minutes; the failure row and the `user-prompt` row check it, so a successful tool call
costs nothing. The guard never blocks. `hooks.loop-guard.mode` is `nudge` (default) or `off`, and
`hook-events --summary` prints the notes, the silent repeats and the slow-turn notes.

### Design constraints shared by both hosts (don't regress these)

- The binary always exits `0`, so it only nudges: a non-zero exit from a pre-write hook can
  block the edit on some hosts.
- The `pre-edit` reminder is cheap because it is gated per file path (a hashed marker under
  `<tmpdir>/skill-hook-pre-edit-file-<hash>.<session_id>`), so a re-edit of a file already reminded
  about stays silent, but each newly touched file still gets one reminder. It does not fire on
  every edit, and it is not muted after the session's first file either.

## Claude Code

### How it is wired (orchestrator + binary)

`skill-router-reminder.sh` is a thin orchestrator: the settings entry locates it via
`$CLAUDE_PROJECT_DIR` (a Claude Code variable, legitimately named there); the script forwards the
mode (`session-start`/`pre-edit`/...) and the stdin payload to the installed binary, after exporting
`PULSARULES_PROJECT_DIR`, `PULSARULES_SKILLS_DIR` (the project's `.claude/skills`, then the user's),
and `PULSARULES_LOG_PATH=$CLAUDE_PROJECT_DIR/.claude/hook-execution.log`. If the binary is absent the
script exits `0` (no-op).

A global install (`install --global`) writes the same script under the user's Claude directory
(`~/.claude`, or `$CLAUDE_CONFIG_DIR`), and its settings entry names that script by absolute path.
Its binary, log and skills live there too. When the project also has its own install, the global
script exits `0` and lets the project hook run alone.

Claude Code's own hook events map onto the shared modes above like this:

| Claude Code hook                                | Mode             |
|-------------------------------------------------|------------------|
| `SessionStart`                                  | `session-start`  |
| `SubagentStart`                                 | `subagent-start` |
| `UserPromptSubmit`                              | `user-prompt`    |
| `PreToolUse` matcher `Write\|Edit\|MultiEdit`   | `pre-edit`       |
| `PreToolUse` matcher `Grep\|Glob\|Bash`         | `pre-search`     |
| `PreToolUse` matcher `.*`                       | `tool-calls`     |
| `PreToolUse` matcher `mcp__<agent-lsp>__.*`     | `capability`     |
| `PostToolUse` matcher on references tools       | `refs-mark`      |
| `PostToolUse` matcher `Write\|Edit\|MultiEdit`  | `post-edit`      |
| `PostToolUse` matcher `Skill`                   | `post-skill`     |
| `PostToolUse` matcher `mcp__tracker__.*`        | `post-tracker`   |
| `PreToolUse` matcher `AskUserQuestion`          | `pre-ask`        |
| `Stop`                                          | `stop`           |
| `SubagentStop`                                  | `subagent-stop`  |
| `PreToolUse` matcher `SubagentHandback`         | `subagent-handback` |
| `SessionEnd`                                    | `session-end`    |

With `mcp.tracker_server` set, the `post-tracker` matcher is `mcp__<tracker_server>__.*` instead.

### Claude Code-specific design constraints

- The hook lives under `.claude/` (gitignored) and is wired into `.claude/settings.json` (or
  `settings.local.json` with `--hooks-scope local`).
- A freshly installed hook only goes live after `/hooks` is opened once or the
  session restarts (`SessionStart` then fires next session).

## opencode

`opencode-plugin.js` gives opencode 2.x the same governance context Claude Code gets from
`skill-router-reminder.sh`, through opencode's plugin API. opencode 1.x has no stored instructions
and refuses the file; `install` warns when the `opencode` on PATH is 1.x.

The entry is installed to `.opencode/plugins/`. It imports `.opencode/pulsarules/host.js`
(`opencode-host.js`), which locates and runs the binary and sits outside `plugins/`, where opencode
would load it as a plugin of its own. `install` writes the module first and `uninstall` removes the
entry first, so no entry is left without its module. The two files go together: if
the module is missing or older than the entry, no hook runs, and `install` repairs both.

The plugin decides only where a text goes, and the binary decides what to say and how often. The
provider caches the prompt as a fixed prefix, so one changed byte in the system text makes the whole
conversation uncached. The system text therefore gets one constant entry, and everything that varies
goes at the end of the conversation:

| opencode event | Binary mode | Where the answer goes |
| --- | --- | --- |
| `prompt`, until one succeeds for the session in this process | `session-start`, or `subagent-start` in a child session | stored instruction entry `pulsarules` |
| `prompt`, every one of a main session | `user-prompt` | synthetic message, no turn started |
| `execute.after` of `write`, `edit` or `patch` | `post-edit` | the tool result |
| the same inside Code Mode (`codemode: true`) | `post-edit` | synthetic message, as a program may read the result |
| `experimental.idle`, after a turn that wrote a file | `stop`, with the last prompt | synthetic message that continues the turn, once per prompt |
| `session.compaction.ended` of a main session | `session-start` with source `compact` | the same entry; the same text changes nothing |
| the same of a child session, and `session.revert.committed` | `session-start` with source `compact` | nowhere: it only clears what counts as told |

- opencode stores the entry and freezes it into the system text. A later change of the entry reaches
  the model as a message, and only a compaction, which rewrites the prompt anyway, folds it in.
- Nothing runs before a model call or after a command that only reads, and a turn that wrote
  nothing has no end-of-turn check.
- The payload's `cwd` is the directory opencode was opened in, which relative tool paths start from.
- opencode turns a rejected plugin callback into a failed turn, so every callback is `guarded`. A
  hook that fails is reported to opencode's log and the turn goes on.
- `.opencode/bin/` is not tracked, so a fresh clone has the plugin and no binary. The plugin says so
  once, in the entry `pulsarules-missing`. A second checkout borrows the binary of the main one.
- `pre-edit`, `pre-search` and `session-end` are not wired: `execute.before` has no text the model
  reads back, and there is no session-end event.

A plugin that opencode refuses leaves only a warning in its log. To check, run
`opencode plugin list` while opencode is open: `pulsarules-governance` is listed when it loaded, and
a refused plugin shows `-` as its id.

### opencode-specific design constraints

- The plugin lives under `.opencode/` (gitignored) and is registered as an opencode plugin.

## Behaviour changes of the trigger table

Every behaviour is now a row of the trigger table, and its conditions come from the project facts
(the same languages, MCP servers and skills `pulsarules_cli facts` prints). That replaced a few
ad-hoc checks, so these outcomes differ from the earlier hooks:

- `pre-search` no longer needs the `gopls-navigation` skill installed: it needs the MCP server.
- A project with only a `go.work` file fires `pre-search`: the language detector sees its modules.
- A nested module with no `go.mod` at the project root fires `pre-search` for the same reason.
- A root `go.mod` in a project whose config sets `languages: [dart]` does not fire `pre-search`:
  the configured list replaces detection.
- `exec_command`, a Codex tool name the earlier `pre-search` matched, is dropped from the Codex
  matcher.
- The Codex tracker check reads the Codex `config.toml` (user and project `.codex`), not only the
  JSON MCP files.

## Pre-search steering

`pre-search` is one block-then-remind row plus one nudge row per language (`pre-search-deny`,
`pre-search-nudge-go`, ...) over a per-language table in `internal/hook/steer/table.go`: language,
MCP command, tool names with a use phrase, the rename tool. The steered languages are the keys of
the language-to-server table in `internal/host/mcpserver` (a language it does not list, such as
Svelte, is never steered), the file extensions come from the language table, and the type names
are the language ids plus the usual short alias (`py`, `ts`, `js`). Go (`gopls`) and Dart (`dart`)
are two rows of data and every `agent-lsp` language shares one row shape, so a language that gets
a dedicated server only changes the server table. The block-then-remind row keeps one marker per
agent and language: the first deny-worthy search is blocked, the next ones pass, and a reminder
(`pre-search-remind.txt.tmpl`) follows after the configured calls or minutes. Each
language has its own nudge marker, so a Go nudge does not silence a later Dart one. The texts are
`pre-search-deny.txt.tmpl` and
`pre-search.txt.tmpl`, filled from the table and the server name the project actually configured
(found by command, so a renamed server is named correctly).

`internal/hook/searchintent` classifies the search with small scanners and no regular expression.
A search is steered only when every condition holds, and any doubt allows it:

- Grep takes `pattern`, `glob`, `type` and `path`. Bash is split into commands on `&& || ; |`
  and newlines, honouring quotes; a backslash-newline continues the line, a heredoc body is
  skipped (an unfinished one means no search), `cd` moves the base for the later commands,
  redirections are ignored, and a command with `$` or a backtick is skipped. `grep`, `egrep`, `fgrep`, `rg`, `ag`
  and `git grep` are searches; `find` and the Glob tool only list files and so only nudge.
- The language is named by a type (`-t go`, `--type=go`, the Grep `type`), a glob (`-g '*.go'`,
  `--include=*.go`, the Grep `glob`, a `git grep -- '*.dart'` pathspec) or a path with its
  extension. Two languages named at once is a doubt. A negated glob names nothing.
- Never steered: a path outside the project or under a skip directory (the facts' walk skips), a
  `.log .txt .json .md .yaml .yml .out` file or type, a search filtering a pipe with no path
  (`go test ./... | grep FAIL`), `rg --files`, and any pattern that is not identifier-like.
  Identifier-like means one word of letters, digits and `_` (at least three characters) after
  dropping `\b`, `func `, `type `, `class `, a trailing `(` and a `pkg.` qualifier, and it is
  camel-humped, holds `_`, carries a `pkg.` qualifier, or followed `func `, `type ` or `class `.
  A single Titlecase word such as `Deprecated` may be prose, so it only nudges. A token with no
  lowercase letter, such as the env key `ACMEAPP_TOKEN` or `HTTP_PORT`, is a string literal that
  no language server indexes, so it is never steered. `ERROR`, `TODO`, `connection refused` and
  `foo` are plain text.
- Deny needs the language named by the search itself. A bare search with no language is steered only
  when the nearest module root above its path belongs to one steered language, and then it nudges.
- The language must be in the project's languages and its MCP server configured for the calling host
  (Claude Code reads `.mcp.json` and `~/.claude.json`, Codex reads `config.toml`). Otherwise the
  search runs.

Deny is the default for Go and nudge for Dart (the Dart MCP has no references tool, and `lsp` and
`analyze_files` answer "No roots set" until a root is registered). The reason names the exact
tools, for Claude Code it adds a ToolSearch `select:` line (Codex has no deferred tool loader, so
it is left out), and for Go it tells the agent that go_search returns 10-14 KB, so the query is qualified (`pkg.Name`). Every
deny, reminder and nudge opens with the ToolSearch line because the tools are deferred. In a
linked worktree the MCP answers for the main checkout, so the text points to the gopls CLI run
there (`gopls workspace_symbol`, `references`, `definition`) and skips that line. The worktree is
found from the Grep path, the Bash `cd` (also in a subshell) and path arguments, and the first
`.git` entry on the way up; it counts only when it shares the project's git directory and is not
the project root itself. Without gopls on PATH the search is only nudged, and the nudge says the
MCP cannot see symbols that exist only in the worktree and suggests a bounded grep. For Dart the
text tells the agent to load `mcp__dart__roots` and call it with `{command: add, uris:
[file:///abs/project]}` first. Claude Code shows the deny
reason to the model, so the reason is not repeated as `additionalContext`. Codex documents the same
deny shape, so it gets the same output; that is read from its hook docs, not yet confirmed in a
live Codex session. Running a search of the denied language again (same agent) proceeds: the
engine records the block per agent and language. A nudge fires once per agent
(`frequency` changes that), a subagent is steered like the main agent unless `subagents: false`,
and Codex reports no `agent_id`, so its once per agent is once per session.

## Prompt skill ranking

On every UserPromptSubmit the `skill-rank` row ranks the installed skills against the prompt and the
tail of the transcript (recent turns, tools, file extensions, non-empty thinking) and names up to
three of them once per session; compaction clears the markers. Claude Code is told to load each
with the Skill tool, Codex to mention it as `$skill`. `hooks.skill-rank` in the project config sets
`mode: off`, `top_k` (1..5), `tail_turns` (1..40) and `thinking`. An unreadable transcript falls back
to the prompt alone.

Antigravity has no UserPromptSubmit; the row runs on PreInvocation, which carries `lastUserInput`,
and injects the names as a system message; the agent is told to read each SKILL.md under
`.agents/skills`. It fires that hook on every model call, so the once-per-session markers keep
repeats silent, and the per-call turn reset also clears the turn markers each call. opencode runs the
row from the plugin's `prompt` hook, once per prompt, and the names arrive as a message.

## Whole-file read guard

A PreToolUse row (`whole-read`, mode `pre-search`, matcher `Read|Bash`) stops an agent from pulling a
whole source file into context. It judges how many lines a call reads against the file's real line
count: `Read` without `offset` and `limit`, `cat` (also `cat < file`), `head -n K` or `--lines=K`,
`tail -n K` or `-n +K`, `sed -n A,Bp` and a `sed` without `-n` or `-i` that prints everything or only
substitutes, `nl` and `awk 1` or `awk '{print}'` count; a `cat` piped into another command (other than
`cat` or `tee`) or redirected to a file does not, and neither does a read of 300 lines or fewer.
The default is a deny that names the line count, a shell-quoted bounded `sed` or `Read` range and, for
Go, the `go_file_context` and `go_search` tools of the wired gopls server with their ToolSearch line
(the gopls CLI inside a linked worktree when it is on PATH; a submodule is not a worktree). The deny
repeats on every call: the way through is a bounded read, or `mode: nudge|off` and `lines` in
`hooks.whole-read` (`deny` is the default, `lines` defaults to 300). A nudge only adds the note, once
per file and agent. Each deny or note is appended to the hook event log as a `whole-read` event with the
tool and a short digest of the path, so compliance can be counted.

Known gaps, not judged: `python` or any script that opens the file, `git show`, `grep ''`, `bat`,
`less` and `more`.

## Guards

The `guard` rows run in the mode `pre-search` (`subagent-model` in `tool-calls`, which already sees
every tool, so an installed hook block needs no new matcher) and deny a call by what it does, not by how often it
happens. `hooks.guards.<name>` takes `deny` or `off`; there is no nudge, because a note that arrives
with the secret already printed protects nothing.

- `env-read` (on by default) denies `Read`, a content `Grep` and the common printing shell commands on
  `.env` and `.env.<name>`. The deny text names the ways that do not print a value, so the agent has
  a next step and does not retry.
- `read-only-git` (off by default) denies a git command outside a list of reading ones when the calling
  subagent cannot edit files. The host already removes the edit tools from such an agent; this closes
  the shell. The allowed commands are the list, not the forbidden ones, because an alias can hide a
  writing command.
- `publish` (off by default) denies `git push`, the writing `gh` and `glab` commands and the publish
  command of the common registries, from any agent. The hook can only deny, not ask, so the text tells
  the agent to hand the command to the user.
- `subagent-model` (off by default) denies an `Agent` call with no `model` unless the agent's own
  frontmatter names one other than `inherit`. The agents this tool installs name theirs.

Known gaps, not judged: an interpreter that opens the file, `bash -c`, `git show`, `git diff`, a
`while read` loop, `docker compose config`, `find -exec`, command substitution, a name such as
`prod.env`, and hosts whose hook has no shell or read event (opencode, Antigravity).

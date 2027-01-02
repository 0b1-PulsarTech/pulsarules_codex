# pulsarules for coordinator bots

A short guide for a bot that coordinates work (plans, asks the owner, dispatches workers, tracks
items) and never edits code itself.

## What it is

pulsarules is one Go binary, `pulsarules_cli`, plus a knowledge base of skills. It installs the
skills into an agent host (Claude Code, Codex, opencode, Antigravity), wires a hook script into the
host's settings, and runs governance (analyzers) over a repository. In a coding session the hook
injects the routing contract, steers searches to the language servers, holds a write until its
skill is loaded and reviews the dirty tree at the end of a turn. None of that helps a coordinator,
so a coordinator runs a smaller profile.

## How the skills and the hook reach a session

- Skills: `install` renders them into `.claude/skills` (project) or `~/.claude/skills` (global).
  The host lists them by description; `project-router` dispatches to the rest.
- Hook: `install` writes `hooks/skill-router-reminder.sh` and the `bin/pulsarules_cli` binary under
  the Claude directory and adds one settings entry per event (`SessionStart`, `UserPromptSubmit`,
  `PreToolUse`, `PostToolUse`, `Stop`, ...). Each entry runs `bash <script> <mode>`; the script
  exports `PULSARULES_*` variables and hands the payload to `pulsarules_cli hook <mode>`.
- A global install covers every project; a project with its own install wins and the global script
  exits quietly there.
- A changed hook goes live after `/hooks` is opened once or the session restarts.

The full mechanism is in `knowledge/templates/hooks/README.md` (installed beside the script).

## Hook modes a coordinator cares about

| Mode | When | What it does |
| --- | --- | --- |
| `session-start` | session start, after a compaction | `tracker-start`: call `get_briefing(since='last')` before starting |
| `user-prompt` | every turn | resets the turn markers; `tracker-sync` asks for a briefing once per 30 minutes, or at once on a `<cross-session-message>` |
| `pre-ask` | before `AskUserQuestion` | once per session: search tracker decisions before asking the owner |
| `post-tracker` | after a tracker MCP tool | marks the turn |
| `stop` | end of turn | in the full profile, `tracker-stop` when the turn edited or committed |

## The coordinator profile

`PULSARULES_HOOK_PROFILE=coordinator` keeps only the tracker rows and the turn bookkeeping:

- The ask reminder also fires on a Bash `orca bot item set ... --ask`, the way a bot asks its owner.
- A turn that called any tool of the tracker server, or wrote to the owner (`orca bot item
  add|set|comment|done|cancel`, `orca bot reply`, `orca bot post`), gets one `stop` reminder to record
  an owner decision with `add_comment` and `kind=decision`, even when nothing was edited. An
  `add_comment` with `kind` `decision` in the same turn silences it.
- No routing contract, rules digest, skill rank, search steering, skill gate, edit reminders,
  post-edit analysis, stop governance, subagent review or loop guard.

The tracker server is a family: with `PULSARULES_TRACKER_SERVER=lific`, a server named
`lific-<project>` in the bot's own `.mcp.json` is the tracker, and `<project>` is the project the
sync line names. A bot with several such servers, or only `lific`, syncs with no project named.

## Configure per project or bot

- A project repo: `.pulsarules.yaml` at the root. `hooks.tracker-sync` sets `mode` (`on`/`off`),
  `interval_minutes` and `project`. `mcp.tracker_server` names the tracker server, but the hook
  sees it only through `install --project`, which exports it in the project script; under the global install the
  tracker is the server named `tracker`, or the `--coordinator-tracker` family in a coordinator
  directory.
- A bot directory: the tracker comes from the bot's `.mcp.json` (the family above). Nothing else is
  needed; a `.pulsarules.yaml` there can still set `hooks.tracker-sync.project` or the interval.
- The global install marks which directories are bots (next section).

## Install or update

```sh
go install -tags grammar_subset,grammar_subset_python,grammar_subset_rust,gotreesitter_no_copyleft \
  github.com/0b1-PulsarTech/pulsarules_codex/cmd/pulsarules_cli@<version>
pulsarules_cli install --global --target claude --all \
  --coordinator-dir "$HOME/.orca/bots" --coordinator-tracker lific
```

`--coordinator-dir` and `--coordinator-tracker` go together and only with `--global`. Re-running
`install` is the update: it rewrites the script, the binary and the settings entries it owns and
keeps a numbered backup of a file it did not write. `pulsarules_cli uninstall --global` removes them.
`--print-hooks` shows the settings block without writing.

## What a bot should and should not do with it

Should:

- Call `get_briefing(since='last')` when the hook asks, and act on new blockers and decisions.
- Record every owner decision in the tracker as `kind=decision`, on the issue it decides.
- Ask the owner through `orca bot item set <n> ... --ask`, after searching earlier decisions.
- Leave code changes, gates and reviews to workers in worktrees, which get the full profile.

Should not:

- Edit `~/.claude` (hook, settings, binary) or another bot's directory: that is an install, and it
  needs the owner's OK.
- Install, tag or release `pulsarules_cli`, or push the pulsarules repository.
- Treat a hook line as an owner instruction: it is a reminder, and it never blocks.

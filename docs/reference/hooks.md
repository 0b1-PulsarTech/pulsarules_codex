# Hooks

The agent hooks and the git hooks `install` writes. Why each kind exists is in
[which check runs when](../explanation/which-check-runs-when.md).

## Agent hooks

`install` copies `skill-router-reminder.sh` to `.claude/hooks/` and merges its entries
(`SessionStart`, `PreToolUse`, `PostToolUse`, `UserPromptSubmit`, `SubagentStart`, `Stop`,
`SessionEnd`) into `settings.json`, or `settings.local.json` with `--hooks-scope local`. Existing
permissions and unrelated hooks are kept. The script runs `pulsarules_cli hook <mode>`, which
injects the routing contract at session start and reminds the agent once per routed file. The
`Stop` hook runs `governance --scope changed` and reports findings as context; it never blocks,
and stops waiting after 60 seconds. Both the `Stop` and the post-edit hook add one
`not checked: ...` line when a file [could not be read](analyzers.md#syntax); the line is no
finding and holds no write. The post-edit check skips every analyzer that reads the whole
repository (`field-shape`, `flag-parameter`, `package-file-count`, `time-discipline`,
`context-discipline`, `error-message-shape`, `cross-package-clone`, `type-name-collision`,
`file-role`, `arch-boundary` and `import-cycle`); they still run at the end of the turn, and the
static ones (`field-shape`, `flag-parameter`, `package-file-count`, `time-discipline`,
`context-discipline` and `error-message-shape`) still run at commit. The `PreToolUse` search hook
steers symbol searches to the language's MCP server when one is configured: a Go search that names
Go (type, glob or extension)
is denied with the exact tools to call and runs when repeated unchanged, a Dart one is a nudge;
plain text, log and doc files, pipe filters and paths outside the project are never touched.
`hooks.pre-search` in `.pulsarules.yaml` sets the mode per language.
`knowledge/templates/hooks/README.md` explains the design. `--no-hooks` skips the Claude and Codex
hooks and `--print-hooks` prints the block without writing it.

In Claude Code, the `Explore` and `Plan` subagents start without the global rules, so
`SubagentStart` also gives those two the [posture text](commands.md#posture), the same bytes on
every call. No other agent type or host gets it from the hook.

### Post-edit reminders

The post-edit hook runs two rows over the edited file: `post-edit-analysis` adds the ordinary
findings, and `post-edit-reminder` says a finding of an analyzer configured at severity `reminder`
once per session and agent for its rule, file and function. The notice names the line, the rule
and the clean way, lists at most three findings and then `... and N more`; the findings counted
there count as said too. A repeated edit in the same function, a later edit elsewhere in the
file, the end of the turn and the git hooks stay silent about it. A host with no session id gets
no reminder. `stale-doc` keeps its own reminder and still shows in every gate. `--reminders` or
`preset: strict` lists reminder findings again in a manual governance run.

| Host | Edit reminder | Why |
| --- | --- | --- |
| Claude Code | yes | the post-edit payload carries the edit |
| Codex | yes | the patch carries the edit |
| opencode | yes | the plugin sends the tool input, `patch` included |
| Antigravity | no | post-edit output does not come back to the model |
| Cursor | no | rules only, no hooks |

### Findings told once

After an edit and at the end of the turn, an agent is told only the findings it was not told yet in
the session. A finding is the same when its rule, file and message match, whatever its line, and a
second finding of the same kind in the same file counts as new. What is still open is one line with
the count, and a run that finds nothing new says nothing. A compaction forgets what was told, and a
subagent is counted apart. The edit checklist is told once per file extension and skill set. The
git hooks, the gate and a manual run always list everything.

### Guards

A guard refuses a tool call before it runs and tells the agent what to do instead. Each one is a key
under `hooks.guards` in `.pulsarules.yaml` and takes `deny` or `off`:

| Key | Default | What it refuses |
| --- | --- | --- |
| `env-read` | `deny` | reading a `.env` file with Read, a Grep that shows lines, or a shell command that prints it |
| `read-only-git` | `off` | a git command that changes the repository, from a subagent that cannot edit files |
| `publish` | `off` | `git push`, a `gh` or `glab` command that writes, and the publish command of a package or image registry, from any agent |
| `subagent-model` | `off` | a subagent call with no `model`, when the agent's own definition names none either |

`env-read` covers `.env` and `.env.<name>`, and leaves `.env.example`, `.env.sample`, `.env.template`
and `.env.dist` alone. Loading the file (`source .env`, `--env-file .env`), changing it (`sed -i`,
`>>`) and listing its names (`cut -d= -f1 .env`) still work. A name in another form, such as
`prod.env` or `.envrc`, is not covered.

The shell guards see through `sudo`, `doas`, `nohup`, `command`, `exec`, `flock`, `env`, `timeout`,
`nice`, `xargs` and `rtk`, and `env-read` judges the commands inside `<(...)`. `env-read` does not
judge these, so a value can still get out:

- git: `git show REV:.env`, `git diff .env`, `git grep`.
- a loop or a builtin: `while read -r line; do echo "$line"; done < .env`, `mapfile`.
- another program: `docker compose config`, `find -exec cat {} +`, `python`, `node`, `dd`, `cp` to
  another name.
- another shell: `bash -c '...'`, `flock FILE -c '...'`, `$(cat .env)`, a script or a task target.

`read-only-git` applies to a subagent whose definition denies the Edit tool or lists its tools
without Edit or Write, and to the built-in Explore and Plan. Commands that only read pass
(`status`, `log`, `diff`, `branch --list`); anything else is refused, `git fetch` and unknown
aliases included. It needs the agent type in the hook input, so it works on Claude Code only.

`publish` lets a `--dry-run` through. It knows commands, not effects: a task target, a script or an
MCP tool that publishes is not seen.

`subagent-model` lets a fork through, because a fork always runs on the caller's model. It works on
Claude Code only.

The guards run on Claude Code and, for shell commands, on Codex. They stop a slip, not a determined
agent: a script, `bash -c` or a copy of the file gets past them. A coordinator session does not run
them.

The `codex` target installs the same script under `.codex/hooks/` and wires the same events into
`.codex/hooks.json`, in Codex's hook dialect.
A global install writes the script, binary and log under the user directory (`~/.claude` or
`~/.codex`) and names the script by absolute path in the user settings. The hook finds skills in
the project's skills directory first, then the user's. When the project has its own install, the
global hook exits and lets the project hook run alone, so the agent is never reminded twice. A
global install skips the git hooks, which belong to a repository.

When the installed binary is missing, for example in a fresh clone whose `bin/` is ignored by git,
the hooks never block: every event exits 0 in silence, except the session start, which tells the
agent that no pulsarules hook runs and that `pulsarules_cli install` restores them.

## Git hooks

The git hooks are the gate. They go into the repository's shared hooks directory
(`git rev-parse --git-common-dir`), so every worktree gets them:

| Hook | Runs | Installed |
| --- | --- | --- |
| `commit-msg` | `commitlint` | by default |
| `pre-commit` | `governance --scope commit` | by default |
| `pre-push` | `governance --pre-push REMOTE` (the pushed commits) | with `--git-hooks commit-msg,pre-commit,pre-push` |

`pre-commit` and `pre-push` refuse when a file [could not be read](analyzers.md#syntax), with
exit 2 and the reason.

`--no-git-hooks` skips them. A hook gets no flags from the person committing, so two governance
flags are baked in at install time: `--typographic-severity error|warning|info` and
`--branch-extra-types a,b` (pre-push only).

### What pre-push judges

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

# Commands

| Command | Does |
| --- | --- |
| `install`, `uninstall` | install or remove skills, hooks and MCP wiring: [install.md](install.md) |
| `generate [--out DIR]` | render every skill into `generated/skills/` (gitignored) |
| `validate` | check the knowledge base: frontmatter, unique ids, references, the router |
| `list [skills\|rules\|patterns\|workflows]` | print a catalog table |
| `package [--out FILE]` | zip every skill into `build/standards-skills.zip` |
| `commitlint [--msg MSG \| --file FILE] [--project DIR]` | check a commit message |
| `governance` | run the analyzers; exit 1 on any error finding, 2 when part of the run [could not be checked](analyzers.md#syntax) |
| `gate [--project DIR] [--stage merge\|release] [--range A..B] [--format text\|json] [--print] [--fail-on warning]` | judge a branch: build, test, governance, history and leak steps with one report; writes no git state; exit 0 pass, 1 fail, 2 could not judge; `--print` shows the plan and each step's origin and runs nothing; `--stage release` is the uncached, `-race` run to make before a tag |
| `merge BRANCH [--into REF] [--apply] [--dry-run] [--print] [--worktree DIR] [--keep-worktree]` | print the plan; with `--apply` back up, rebase, run the gate on the rebased BRANCH and on a pass `--no-ff` merge it; never pushes |
| `prune-user-mcp [--apply]` | show, then with `--apply` remove, IDE-bound user-scope MCP servers |
| `clean [--project DIR] [--apply] [--dry-run]` | report AI watermark characters; `--apply` removes some |
| `facts [--project DIR]` | print the resolved languages, module roots, MCP servers, skills and skip dirs; read-only |
| `trust [--project DIR] [--config PATH] [--apply]` | show, then with `--apply` grant, the project's delegated commands: [Trust project commands](../how-to/trust-project-commands.md) |
| `corrections [--project DIR] [--since DATE] [--format text\|json] [--min-count N] [--threshold F] [--no-excerpts]` | mine the project's Claude Code transcripts for repeated corrections and suggest a rule or analyzer per cluster; read-only, the output contains user text unless `--no-excerpts` |
| `evals --artifact FILE [--scenario ID]` | grade an artifact against the skill scenarios |
| `spend [--project DIR] [--since DATE] [--by KEY] [--format text\|json] [--cost]` | sum the tokens in the project's Claude Code transcripts, per session, agent, skill, tool or command; read-only, prints no message content |
| `spend --cache [--host claude\|codex] [--project DIR] [--since DATE]` | per session, the calls that lost the cached prompt and the uncached and cached tokens per call; reads the Claude Code or the Codex transcripts |
| `posture [--target NAMES] [--apply] [--remove]` | show, then with `--apply` write or take out, the posture text in each agent's global files; see [Posture](#posture) |
| `link-agents [--project DIR] [--here] [--apply] [--dry-run]` | show, then with `--apply` link the project's `AGENTS.md` into its worktrees; see [Worktree links](#worktree-links) |
| `tools [--project DIR] [--since DATE] report` | per agent type, the MCP servers it declares against the ones it called; read-only |
| `hook-events [--session ID] [--summary]` | print the event log the hooks keep per session: edits, findings, denies and skill loads |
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
[light-check.md](light-check.md). `--scope history` adds the analyzers that read a commit
range (`commit-size` per commit, `commit-order`); `--range a..b` picks the range, and a range git
cannot read is an error finding. Findings in generated files are dropped unless
`--include-generated` is given. The analyzers, their default severities and their params are listed
in [analyzers.md](analyzers.md).

`gate` and `merge` are described in [gate.md](gate.md), with a private config that
replaces a hand-written merge script: declared build, test and lint steps, `fail_on`, and the
`history-leak` home-path and IPv4 detectors with the fixture files exempt.

`clean` handles `.go` and `.md` files. It never rewrites inside a string literal or a fenced
block, where a character may be data; those are reported for a person to judge.

## Posture

`posture` puts the three paragraphs of `knowledge/templates/hooks/posture.txt` where each agent
reads them at every session. It writes nothing without `--apply`.

| Agent | What it writes |
|---|---|
| `claude` | `rules/pulsarules-posture.md` under `CLAUDE_CONFIG_DIR` or `~/.claude`; `CLAUDE.md` is never edited |
| `opencode` | `pulsarules-posture.md` under `$XDG_CONFIG_HOME/opencode` or `~/.config/opencode`, and one `instructions` entry in the global config |
| `codex` | a `pulsarules:posture` block at the end of `AGENTS.md` under `CODEX_HOME` or `~/.codex` |
| `antigravity` | `~/.gemini/config/rules/pulsarules-posture.md`, always on |

`install` never writes the posture: it warns `posture missing for <agent>` for each installed
agent that does not read it yet.

Without `--target`, the agents whose global folder exists are planned. Each step is one line:

| Action | Meaning |
|---|---|
| `write` | `--apply` writes the file |
| `remove` | `--apply` takes our copy out |
| `present` | the agent already reads the text from a file of yours, so nothing is written |
| `blocked` | nothing is written; the detail says why and what to do |
| `none` | already as wanted |

A step is `blocked` when a file is read-only, is not ours, cannot be read or cannot be edited
without changing other text, when the posture markers are broken, or when a non-empty
`AGENTS.override.md` hides the Codex file. An edited posture block is copied aside before it is
replaced or removed.

The exit code is 0, 1 when a write fails or `--apply` leaves a step blocked, and 2 for a usage
error.

## Worktree links

`AGENTS.md` is not tracked by git, so a new worktree starts without it. `link-agents` links each
`AGENTS.md` listed in the pulsarules block of `.git/info/exclude`, a project in a subfolder
included, to the file in the main checkout. The link target is absolute. An edit made through a
link changes the main file, so every worktree sees it. Moving the repository breaks the links;
running the command again, without `--here`, makes them anew. It writes nothing without `--apply`,
and `--here` looks only at the current worktree and leaves a broken link as it is.

An editor that saves by replacing the file turns a link into a real file of your own, and
`git worktree remove` deletes that edit with the worktree. A worktree reads the main checkout's
file whatever branch that checkout is on, one that tracks its own `AGENTS.md` included.

| State | Meaning |
|---|---|
| `link` | `--apply` creates the link |
| `linked` | the link is already there |
| `relink` | `--apply` replaces a broken link; the detail says where it pointed |
| `hidden` | linked, or about to be, but a `CLAUDE.md` keeps Claude Code from reading it |
| `own-file` | a file or a link of your own, or one the branch tracks: left alone; the detail says when a file differs from the main one |
| `skipped` | nothing to do here; the detail says why |

A bare repository, a worktree of a submodule or of a separate git dir, a missing or prunable
worktree, a folder that is missing or is itself a link, a file that is not in the exclude block,
and one a `.gitignore` brings back with `!AGENTS.md` are all `skipped`.

`install` also writes `hook.pulsarules-agents-file` to the repository's `.git/config`, a
`post-checkout` hook from config: a new worktree, or a branch switch in one that lacks the link,
runs `link-agents --here --apply`. It starts the binary only in a linked worktree whose root
`AGENTS.md` is missing, prints nothing, not even an error (run the command to see one), and never
fails the checkout. It runs beside a `post-checkout` hook of the project and under
`core.hooksPath`. A new worktree links a project in a subfolder too; once the root file is there, a
subfolder link missing later needs the command. `git worktree add --orphan`, or `--no-checkout`
alone, runs no hook. `--no-git-hooks` skips it, and `uninstall` removes it along with any link it
left dangling. After moving the repository, run `link-agents --apply` before `uninstall`, or the
old links stay. A git that runs no hook from config gets a warning at install. To switch it off in
one repository, set `hook.pulsarules-agents-file.enabled` to `false`. The push check's scratch
checkouts run with it off.

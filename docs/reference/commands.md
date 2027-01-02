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

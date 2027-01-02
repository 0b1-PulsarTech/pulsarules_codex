# Install reference

What `install` and `uninstall` accept and write. The first run is in the
[tutorial](../tutorials/first-check.md). MCP wiring is in [mcp-servers.md](mcp-servers.md) and the
hooks in [hooks.md](hooks.md).

## Flags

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
- A project install writes a language's skills only when that language is recognised or named. An
  empty directory, one with only unknown files and a language no skill targets (Rust) get the
  language-neutral skills, and with `--all` `install` says so and names `--languages`. Markers decide
  first, within `language_depth`; only when no marker decides does a file extension, or a `go.mod`
  or `go.work` at any depth, count.
- `--languages go,dart` overrides the detected languages for that run only and is never written; to
  keep a choice, set `languages:` in `.pulsarules.yaml`. A reinstall prunes the skills of a language
  that no longer fits when the set comes from `--languages` or `languages:`, or when it holds no
  language a skill targets; any other detected set is a guess, keeps them and prints a hint. Nothing
  is pruned for a missing language when part of the tree could not be read (a failed git listing, a
  locked or linked directory, a file or submodule not checked out), or when the disk holds a module
  detection skips, such as one git ignores or a nested repository; `install` warns, and
  `--languages none` prunes anyway. Only a skill that carries the pulsarules marker is removed. A global install
  never prunes. A legacy `.pulsarules-languages.json` is
  deleted by `install` and `uninstall`; when its non-empty list differs from what a plain install
  would detect, and `.pulsarules.yaml` sets no `languages:`, `install` prints
  `add to .pulsarules.yaml: languages: [...]` and edits no yaml. A global install belongs to no
  project, so it scans nothing and installs every language unless `--languages` says otherwise. For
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

## Targets

| Target | Skills | Also writes |
| --- | --- | --- |
| `claude` | `.claude/skills` | hooks in `.claude/settings.json`; MCP in Claude local scope (`.mcp.json` without `claude`) |
| `codex` | `.agents/skills` | `AGENTS.md`; `.codex/hooks.json`; MCP in `.codex/config.toml` |
| `antigravity` | `.agents/skills` (`~/.gemini/config/skills` global) | always-on rule `rules/pulsarules.md`; hooks in `hooks.json`; MCP in `mcp_config.json` |
| `opencode` | `.opencode/skills` | `AGENTS.md`; `opencode.json` (skills, MCP); a plugin for opencode 2.x |
| `agents` | none | `AGENTS.md` with the routing contract |
| `cursor` | `.cursor/rules/<id>.mdc`, one per skill | one small always-applied pointer rule |

- Under `--global` the `claude` target never writes the MCP servers: Claude rewrites its own user
  file, so `install` prints the `claude mcp add --scope user` command to run instead.
- The `codex` target, project or global, needs two steps in Codex after install: trust the
  project, and approve the hooks with `/hooks`. Its hooks use Codex's own dialect, and a
  `hooks.json` that is a symlink is left alone with a warning. The MCP servers go into one marked
  block of `config.toml`, which `uninstall` removes; a `[mcp_servers.<name>]` entry of your own,
  or a `config.toml` that is a symlink or has an unterminated block, is never replaced.
- The `opencode` plugin needs opencode 2.x, and `install` warns when the `opencode` on PATH is 1.x.
  A plugin of the same name that `install` did not write, or that was edited by hand, is kept as
  `.pulsarules-backup` and replaced. `opencode plugin list`, run while opencode is open, shows
  `pulsarules-governance` when the plugin loaded and `-` when it was refused.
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
- In a project, `AGENTS.md` has one section that is yours, between the lines
  `<!-- pulsarules:project begin -->` and `<!-- pulsarules:project end -->`. Describe the project
  and its commands there: `install` gives it back byte for byte, and editing it makes no backup. A
  file holding only that section is treated as ours. A new section is empty and `install` says
  which file to fill. The placeholder text an earlier version put there is removed when it is
  unchanged apart from CRLF line ends; any other change to it makes it yours. Broken markers (a missing or repeated
  line) leave the file untouched with a warning. `uninstall` deletes the file when the section is
  empty or holds that placeholder, and otherwise leaves the markers and your section. An older file
  with no section has its description, commands and extra sections moved into it; if you had edited
  it, the old file is kept as a backup. A global `AGENTS.md` has no project section.
- The `claude` target writes a project-only `AGENTS.md`: title, ownership line (marked
  `profile=project`) and your section, since the session hook already delivers the standards. A full
  file stays full, `codex`, `opencode` and `agents` turn a project-only one into a full one, and
  `uninstall --target claude` removes only the project-only kind. `--global` writes none, and
  `install` never creates, changes or deletes a `CLAUDE.md`, and an `AGENTS.md` that links to one is
  left alone: move that file over the link. It warns about each non-empty `CLAUDE.md`,
  `.claude/CLAUDE.md` or `CLAUDE.local.md` in the project or above it, your own `~/.claude` aside,
  and about a Claude Code older than 2.1.277, which does not read `AGENTS.md`.
- In a git worktree whose `AGENTS.md` is a link to the one in the main checkout, `install` and
  `uninstall` leave it alone and say where to run. The title is the main checkout's folder name.
  The same holds for a link into another worktree of a submodule or of a bare repository. While
  git cannot answer, a linked `AGENTS.md` is left alone with the reason.

## Running it again, and uninstall

Every step is idempotent: re-running `install` overwrites what it wrote and never duplicates a
settings entry. `uninstall` reverses it; with no `--target` it removes every layout it finds
(`--global`: `claude`, `codex` and `antigravity`), and `--keep-skills` keeps the rendered skills.

## Where ignore entries go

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

Inside a git work tree, in either mode, the block also lists the backup copies of each file it
excludes (`AGENTS.md.pulsarules-backup` and the numbered `.pulsarules-backup.1`, ...). A copy of a
file git tracks stays visible, and `uninstall` drops the copy lines with the file's line.

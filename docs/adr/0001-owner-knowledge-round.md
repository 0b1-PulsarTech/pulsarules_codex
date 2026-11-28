# 0001. Attention hooks, owner skills, and MCP provisioning

## Status

Accepted, 2026-11-28.

## Context

Four skills grew by hand in the user skill directory, outside this repository: a CLI plan/apply
contract, a single-service Go repository layout, a set of the owner's Go patterns, and a team
workflow for an issue tracker. Hand-kept skills drift and carry no analyzer.

The router reminder hook fired on every prompt, chat and operations prompts included, so the model
learned to ignore it.

The gopls navigation skill is installed in Go repositories whose MCP configuration lacks gopls, and
an IDE-bound MCP server at user scope fails to connect whenever the IDE is closed.

## Decision

1. Attention hooks. A hook fires on a real signal, at most once per turn, backed by per-session
   and per-turn marker files. The router reminder moves from every prompt to the first routed edit
   of a turn, and only fires when the router skill has not run in the session. A compaction clears
   the session's markers, so reminders return.
2. Tracker reminders are opt-in. They are active only when the project configures an MCP
   server named `tracker`. Session start asks for the briefing; a turn that edited or committed
   without updating an issue or adding a comment gets one reminder at Stop. They never block.
3. The three Go skills become knowledge in this repository. Owner-only strictness (no `else`, no
   `regexp`, role files `ports.go`, `errors.go`, `models.go`) lives in a strict tier that a project
   enables; when it is enabled the stricter clause wins.
4. Go layouts become two named layouts: a shared base plus a single-service layout added on top. A
   project selects one in its configuration; layout-aware analyzers read the selection.
5. Commit and release policy keeps its defaults (every commit builds, generated code in its own
   commit, a consumed tag never moves). Each default is a per-repository setting: a repository may
   gate only the final tree, regenerate code in CI, or allow moving an unconsumed tag.
6. The team workflow skill ships from a private overlay, never from the public knowledge tree.
   Hosts, keys, paths and project keys come from environment or project-local configuration.
7. Install provisions project MCP entries (gopls for Go projects, the tracker entry, which takes
   no project key because the server takes the project as a tool argument), warns when an installed skill references an MCP server the project does not configure,
   and lists IDE-bound MCP servers from user scope, removing them with `claude mcp remove`
   only on --apply, after a backup.
8. Out of scope: rewriting shell commands for the token-filtering proxy.

## Consequences

New analyzers: commit-size (900 added non-generated lines), no-else and no-regexp (strict tier),
go.mod patch version and toolchain line, gRPC `codes.Unknown`, DML in migrations, CLI exit codes
other than 0, 1 and 2, sibling-module `replace` coverage, `//nolint` with a linter and reason,
commit order for automation files, cross-package clones and type-name collisions, and agent
tooling files tracked in git.

Every new rule is written without private project, host or customer names.

## Compliance

Each analyzer ships with a rule whose frontmatter names it, fixtures, and a failing-then-passing
test. The hooks ship with golden settings blocks and a proof run against an installed scratch
project.

## Notes

Research inputs were the owner's tracker pages and session transcripts; they stay outside the
repository.

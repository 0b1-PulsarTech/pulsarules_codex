---
family: agent-tooling-files
languages: [any]
---

# Agent tooling files family

## Applies to

Applies to: every repository that is not itself shipping such files as its product.

## Clauses

### keep-untracked

Keep `.claude/`, `.codex/`, `.opencode/`, `.agents/`, `.cursor/`, `CLAUDE.md`, `AGENTS.md`, `.mcp.json` and
`opencode.json` untracked; list them in `.git/info/exclude`, not in a committed `.gitignore`.

- Forbidden: Committing an agent tooling file without an allowlist entry.

- Check: No tracked path matches an agent tooling name outside the project's allowlist.

### match-by-segment

Match is by path segment or base name, case-insensitively, so a template such as `AGENTS.md.tmpl` is not an
agent file.

### allowlist-narrowly

A project that must track such a path allowlists it in `.pulsarules.yaml` through the
`agent-tooling-files` analyzer's `allow` globs, scoped as narrowly as the templates or fixtures
it covers. The `paths` param adds further globs to forbid, for example
`.github/copilot-instructions.md` or `GEMINI.md`, which are not forbidden by default.

- Forbidden: Allowlisting a whole tooling directory to silence the check instead of the specific templates.
  The analyzer cannot detect this; only review catches an `allow` such as `.claude/**`.

- Check: Every allow glob names a template or fixture location, not a developer's own setup.

### no-committed-gitignore-entry

A tracked `.gitignore`, at any depth, never names those paths either (any path segment equal to one of the names in {{clauses "keep-untracked"}}, so
`.claude/settings.local.json` and `.claude*` count): the exclusion is local, so it belongs in
`.git/info/exclude`. `pulsarules install` writes every name there except `CLAUDE.md` by default (`--ignore-in auto`); `--ignore-in gitignore` writes `.gitignore` files instead. `.pulsarules.yaml` is meant to be committed and is not part of this check. The `agent-tooling-files/gitignore` finding is a warning, matched
case-insensitively, and the same `allow` globs (matched on the `.gitignore` path) accept a file.

- Forbidden: Naming an agent tooling path in a committed `.gitignore` instead of `.git/info/exclude`.

- Check: No tracked `.gitignore` names an agent tooling path.

### agents-file-only

Put a project's instructions in `AGENTS.md` only, never in `CLAUDE.md`, `.claude/CLAUDE.md` or
`CLAUDE.local.md`: Claude Code reads one of those in place of `AGENTS.md`.

- Forbidden: Project instructions in any `CLAUDE.md` file, or one that only imports `AGENTS.md`.

- Check: No project holds a `CLAUDE.md`.

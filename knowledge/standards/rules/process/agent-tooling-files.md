---
id: agent-tooling-files
name: Agent tooling files
description: AI and agent tooling files are never committed to a repository; a project may allowlist its own templates and fixtures.
tags:
    - git
    - agents
analyzers:
    - agent-tooling-files
enforced_by:
    "3": [agent-tooling-files]
---

# Agent tooling files

> Per-developer AI tooling stays out of the repository: `.claude/`, `.codex/`, `.opencode/`,
> `.agents/`, `.cursor/`, `CLAUDE.md`, `AGENTS.md`, `.mcp.json` and `opencode.json` are excluded locally, never committed.

Applies to: every repository that is not itself shipping such files as its product.

{{define "when"}}
- Staging or committing a file under an agent tooling directory.
- Setting up a new repository or a new checkout.
- A project ships agent file templates or test fixtures that must stay tracked.
{{end}}

{{define "must"}}
1. Keep `.claude/`, `.codex/`, `.opencode/`, `.agents/`, `.cursor/`, `CLAUDE.md`, `AGENTS.md`, `.mcp.json` and
   `opencode.json` untracked; list them in `.git/info/exclude`, not in a committed `.gitignore`.
2. Match is by path segment or base name, case-insensitively, so a template such as `AGENTS.md.tmpl` is not an
   agent file.
3. A project that must track such a path allowlists it in `.pulsarules.yaml` through the
   `agent-tooling-files` analyzer's `allow` globs, scoped as narrowly as the templates or fixtures
   it covers. The `paths` param adds further globs to forbid, for example
   `.github/copilot-instructions.md` or `GEMINI.md`, which are not forbidden by default.
4. A tracked `.gitignore`, at any depth, never names those paths either (any path segment equal to one of the names in item 1, so
   `.claude/settings.local.json` and `.claude*` count): the exclusion is local, so it belongs in
   `.git/info/exclude`. `pulsarules install` writes every name there except `CLAUDE.md` by default (`--ignore-in auto`); `--ignore-in gitignore` writes `.gitignore` files instead. `.pulsarules.yaml` is meant to be committed and is not part of this check. The `agent-tooling-files/gitignore` finding is a warning, matched
   case-insensitively, and the same `allow` globs (matched on the `.gitignore` path) accept a file.

```gitignore
# bad: committed .gitignore
.claude/
CLAUDE.md
```

```gitignore
# good: committed .gitignore names only build output
dist/
```
{{end}}

{{define "forbidden"}}
- Committing an agent tooling file without an allowlist entry.
- Naming an agent tooling path in a committed `.gitignore` instead of `.git/info/exclude`.
- Allowlisting a whole tooling directory to silence the check instead of the specific templates.
  The analyzer cannot detect this; only review catches an `allow` such as `.claude/**`.
{{end}}

{{define "validation"}}
- [ ] No tracked path matches an agent tooling name outside the project's allowlist.
- [ ] No tracked `.gitignore` names an agent tooling path.
- [ ] Every allow glob names a template or fixture location, not a developer's own setup.
{{end}}

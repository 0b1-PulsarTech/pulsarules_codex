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
    "allowlist-narrowly": [agent-tooling-files]
target: rules/process/agent-tooling-files.md
---

# Agent tooling files

> Per-developer AI tooling stays out of the repository: `.claude/`, `.codex/`, `.opencode/`,
> `.agents/`, `.cursor/`, `CLAUDE.md`, `AGENTS.md`, `.mcp.json` and `opencode.json` are excluded locally, never committed.

## When

- Staging or committing a file under an agent tooling directory.
- Setting up a new repository or a new checkout.
- A project ships agent file templates or test fixtures that must stay tracked.

## Clauses

### keep-untracked

### match-by-segment

### allowlist-narrowly

### no-committed-gitignore-entry

### agents-file-only

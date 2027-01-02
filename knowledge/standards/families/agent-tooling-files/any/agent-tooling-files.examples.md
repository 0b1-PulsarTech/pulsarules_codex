```gitignore
# bad: committed .gitignore
.claude/
CLAUDE.md
```

```gitignore
# good: committed .gitignore names only build output
dist/
```

```markdown
<!-- bad: CLAUDE.md hides AGENTS.md from Claude Code -->
@AGENTS.md

Run the tests with `task test`.
```

```markdown
<!-- good: AGENTS.md, inside the project section, and no CLAUDE.md -->
## How to run things

Run the tests with `task test`.
```

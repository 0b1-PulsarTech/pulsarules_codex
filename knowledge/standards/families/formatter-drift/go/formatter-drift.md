---
id: formatter-drift
name: Formatter drift
description: A changed Go file is already clean under gofumpt and golines at the project's line length, so formatting never rides along in a later commit.
tags:
    - go
    - formatting
analyzers:
    - formatter-drift
target: rules/process/formatter-drift.md
---

# Formatter drift

> A Go file you change is left exactly as gofumpt and golines would write it. Drift in a commit
> makes the next author's diff carry your formatting.

## When

- Editing or adding a `.go` file.
- Changing the line length the project formats to.
- Adding a formatter command to the project's gate.

## Clauses

### run-formatters-on-change

### project-line-length

### name-formatters-in-param

### install-formatters-on-gate-machine

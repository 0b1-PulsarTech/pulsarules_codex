---
id: cli-kit
name: CLI kit
description: One shared kit owns command registration, the --apply/--dry-run flags, dispatch by a name map and count printing, so no command re-implements them.
tags:
    - go
    - cli
dependencies:
    - cli-commands
target: patterns/infra/cli-kit.md
---

# CLI kit

> A small shared package defines `Command`, `Group` and `Main`; it registers `--apply` and
> `--dry-run` for every command, dispatches by a name map (no switch) and prints counts. A command
> supplies only its plan-or-apply body.

## Applies to

## When

- Adding the first CLI command to a repo, or a new command group.
- A command is about to parse `--apply` or print counts itself.

## Clauses

### name-map-dispatch

### commands-in-groups

### kit-owns-mode-flags

### kit-prints-counts

### usage-errors-in-kit

---
family: cli-kit
languages: [go]
---

# CLI kit family

## Applies to

Reference tools: the standard `flag` package.

## Clauses

### name-map-dispatch

Dispatch through the name map in `Main`, never a `switch` on the command name.

### commands-in-groups

Register commands in a `Group` and reach them through `Main`.

### kit-owns-mode-flags

Let the kit register `--apply` and `--dry-run`, never a command declaring them itself.

### kit-prints-counts

Print counts through the kit, never with ad-hoc formatting.

### usage-errors-in-kit

Return usage errors (exit 2) from the kit, not from the command.

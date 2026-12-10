---
id: cli-commands
name: CLI commands
description: Operational CLI commands are dry by default and print the plan; only --apply writes; exit codes 0/1/2; plan and apply share one function; output carries ids and counts only; writes go through the owning use case; one shared CLI kit.
tags:
    - go
    - cli
dependencies:
    - security
analyzers:
    - cli-exit-code
enforced_by:
    "uniform-exit-codes": [cli-exit-code]
target: rules/infra/cli-commands.md
---

# CLI commands

> Every operational command (backfill, seed, import, purge, maintenance) is dry by default and
> prints its plan; only `--apply` writes; exit codes are 0/1/2; the plan and the apply run the same
> function; output carries ids and counts only; writes go through the owning use case; one shared
> kit owns the flag plumbing.

## When

- Adding or changing a CLI subcommand, a backfill, a seed, an import, a purge or any command that
  can write.
- Deciding where a one-off data fix runs.

## Clauses

### dry-by-default

### only-apply-writes

### plan-and-apply-share-code

### uniform-exit-codes

### output-carries-ids

### writes-through-use-case

### shared-cli-kit

### share-server-composition

### confirm-destructive-by-name

### backfills-run-once

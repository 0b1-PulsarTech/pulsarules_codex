---
family: cli-commands
languages: [go]
---

# CLI commands family

## Applies to

Applies to: any CLI subcommand that can write.

## Clauses

### dry-by-default

Every command is dry by default: it computes and prints the plan and writes nothing.

- Check: Running the command without flags writes nothing and prints the plan.

### only-apply-writes

Only `--apply` writes. `--dry-run` is accepted and has the same effect as no flag. Passing both
is a usage error.

- Forbidden: A command that writes by default, or where `--apply` only works with some other flag.

- Check: `--apply --dry-run` exits 2.

### plan-and-apply-share-code

The plan and the apply come from the SAME function; apply never takes a different path than the
plan it printed. Without `--apply` nothing is written, not even partially.

- Check: A test asserts the plan and the apply use the same computation.

### uniform-exit-codes

Exit codes are uniform: 0 success, 1 failure, 2 usage error (`cli-exit-code` flags any other
integer literal passed to `os.Exit` under `cmd/`).

- Forbidden: An exit code other than 0, 1 or 2.

### output-carries-ids

Output carries ids, counts and codes only (`candidates=12 applied=0 skipped=3`). Never names,
phone numbers, emails, tokens, passwords or hashes. Secrets are read from files and never
printed.

- Forbidden: PII or secrets in CLI output or logs.

- Check: Output reviewed for PII and secrets.

### writes-through-use-case

Writes go through the use case of the owning domain, with its events and audit; never raw SQL.

### shared-cli-kit

A shared kit owns the flag plumbing and registers `--apply` and `--dry-run` for every command
(see the cli-kit pattern).

- Forbidden: Per-command copies of flag parsing, apply handling or count printing.

### share-server-composition

The CLI and the server binary share composition code from `cmd/internal/` (or
`internal/bootstrap`); the CLI never imports the server's main package.

### confirm-destructive-by-name

A destructive command (purge, delete) also requires the target to be confirmed by name
(`--confirm <name>`), in addition to `--apply`.

- Check: A destructive command refuses to run without `--confirm <name>`.

### backfills-run-once

Backfills and data fixes are CLI commands run once per release, never at service boot.

- Forbidden: A backfill or data fix wired into service startup.

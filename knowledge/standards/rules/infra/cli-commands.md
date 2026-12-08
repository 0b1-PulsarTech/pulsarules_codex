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
    "4": [cli-exit-code]
---

# CLI commands

> Every operational command (backfill, seed, import, purge, maintenance) is dry by default and
> prints its plan; only `--apply` writes; exit codes are 0/1/2; the plan and the apply run the same
> function; output carries ids and counts only; writes go through the owning use case; one shared
> kit owns the flag plumbing.

Applies to: any CLI subcommand that can write.

{{define "when"}}
- Adding or changing a CLI subcommand, a backfill, a seed, an import, a purge or any command that
  can write.
- Deciding where a one-off data fix runs.
{{end}}

{{define "must"}}
1. Every command is dry by default: it computes and prints the plan and writes nothing.
2. Only `--apply` writes. `--dry-run` is accepted and has the same effect as no flag. Passing both
   is a usage error.
3. The plan and the apply come from the SAME function; apply never takes a different path than the
   plan it printed. Without `--apply` nothing is written, not even partially.
4. Exit codes are uniform: 0 success, 1 failure, 2 usage error (`cli-exit-code` flags any other
   integer literal passed to `os.Exit` under `cmd/`).
5. Output carries ids, counts and codes only (`candidates=12 applied=0 skipped=3`). Never names,
   phone numbers, emails, tokens, passwords or hashes. Secrets are read from files and never
   printed.
6. Writes go through the use case of the owning domain, with its events and audit; never raw SQL.
7. A shared kit owns the flag plumbing and registers `--apply` and `--dry-run` for every command
   (see the cli-kit pattern).
8. The CLI and the server binary share composition code from `cmd/internal/` (or
   `internal/bootstrap`); the CLI never imports the server's main package.
9. A destructive command (purge, delete) also requires the target to be confirmed by name
   (`--confirm <name>`), in addition to `--apply`.
10. Backfills and data fixes are CLI commands run once per release, never at service boot.
{{end}}

{{define "examples"}}
Clauses 1 to 4 - dry by default, one function builds the plan and the apply runs that same plan, and
the exit codes are 0, 1 and 2.

Bad:

```go
func run(apply bool) {
	if apply {
		purgeAll()
		os.Exit(3)
	}
	fmt.Println("would purge everything")
}
```

Good:

```go
func run(args []string, out io.Writer) int {
	apply, dryRun := parseFlags(args)
	if apply && dryRun {
		fmt.Fprintln(out, "usage: --apply and --dry-run are exclusive")
		return 2
	}
	plan := buildPlan()
	if !apply {
		fmt.Fprintf(out, "candidates=%d applied=0\n", len(plan.Items))
		return 0
	}
	applied, err := plan.Apply()
	if err != nil {
		fmt.Fprintf(out, "apply failed after applied=%d: %v\n", applied, err)
		return 1
	}
	fmt.Fprintf(out, "candidates=%d applied=%d\n", len(plan.Items), applied)
	return 0
}
```
{{end}}

{{define "forbidden"}}
- A command that writes by default, or where `--apply` only works with some other flag.
- Per-command copies of flag parsing, apply handling or count printing.
- PII or secrets in CLI output or logs.
- An exit code other than 0, 1 or 2.
- A backfill or data fix wired into service startup.
{{end}}

{{define "validation"}}
- [ ] Running the command without flags writes nothing and prints the plan.
- [ ] `--apply --dry-run` exits 2.
- [ ] A test asserts the plan and the apply use the same computation.
- [ ] A destructive command refuses to run without `--confirm <name>`.
- [ ] Output reviewed for PII and secrets.
{{end}}

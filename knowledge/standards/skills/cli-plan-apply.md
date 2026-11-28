---
id: cli-plan-apply
name: CLI plan / apply
---

CLI plan/apply governs every operational command that can write: a subcommand, a backfill, a
seed, an import, a purge or any maintenance command. The command is dry by default and prints its
plan; only `--apply` writes; the plan and the apply are one function; exit codes are 0, 1 and 2;
output carries ids and counts only. Reach for it whenever you add or change such a command. It does
not decide how the domain write itself is modelled (see usecase-layout and transactions), only how
the command is invoked and what it prints.

The rules and the pattern below are the composed cli-commands rule and cli-kit pattern.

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

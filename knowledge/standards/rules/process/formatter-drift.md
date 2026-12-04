---
id: formatter-drift
name: Formatter drift
description: A changed Go file is already clean under gofumpt and golines at the project's line length, so formatting never rides along in a later commit.
tags:
    - go
    - formatting
analyzers:
    - formatter-drift
---

# Formatter drift

> A Go file you change is left exactly as gofumpt and golines would write it. Drift in a commit
> makes the next author's diff carry your formatting.

Applies to: every Go project that formats with gofumpt and golines.

{{define "when"}}
- Editing or adding a `.go` file.
- Changing the line length the project formats to.
- Adding a formatter command to the project's gate.
{{end}}

{{define "must"}}
1. Run the formatters on every changed Go file before committing; do not hand-format.
2. Use the line length the project's golangci configuration sets: golines `max-len` (v2) or lll
   `line-length` (v2 `linters.settings`, v1 `linters-settings`), and 100 when it sets none.
3. Name the formatters in the `formatters` param, a list of bare names from `gofumpt`, `golines`,
   `gofmt`, `goimports`, `dart` (it judges `.dart` files only, `dart format`) and `ruff` (it
   judges `.py` files only, `ruff format`, with the nearest ruff config); the analyzer
   is idle without it. The analyzer builds every command line
   itself, so a name with arguments, any other name or the old `commands` key is a config error that
   runs nothing.
4. Install the formatters on the machine that runs the gate; the analyzer reports an info finding,
   never an error, when one is missing.

```go
// bad: a signature past the line length, left for the next author to reflow
func Plan(ctx context.Context, repo Repository, input PlanInput, opts PlanOptions) (Plan, error) {
	return repo.Plan(ctx, input, opts)
}
```

```go
// good: golines wrapped it at the configured length
func Plan(
	ctx context.Context, repo Repository, input PlanInput, opts PlanOptions,
) (Plan, error) {
	return repo.Plan(ctx, input, opts)
}
```
{{end}}

{{define "forbidden"}}
- Committing a changed Go file that gofumpt or golines would still rewrite.
- Lowering the configured line length to make existing drift disappear.
{{end}}

{{define "validation"}}
- [ ] `gofumpt -l` and `golines --dry-run` print nothing for every changed Go file.
- [ ] The line length matches the project's golines `max-len`.
{{end}}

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

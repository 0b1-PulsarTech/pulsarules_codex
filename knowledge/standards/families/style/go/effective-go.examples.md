{{clauses "early-return"}} - early returns, and a default assigned directly instead of an `else`.

Bad:

```go
func label(count int) string {
	var text string
	if count == 1 {
		text = "item"
	} else {
		text = "items"
	}
	return text
}
```

Good:

```go
func label(count int) string {
	text := "items"
	if count == 1 {
		text = "item"
	}
	return text
}
```

{{clauses "deterministic-output"}} - a result built from a map is sorted before it leaves.

Bad:

```go
func names(index map[string]int) []string {
	var out []string
	for name := range index {
		out = append(out, name)
	}
	return out
}
```

Good:

```go
func names(index map[string]int) []string {
	return slices.Sorted(maps.Keys(index))
}
```

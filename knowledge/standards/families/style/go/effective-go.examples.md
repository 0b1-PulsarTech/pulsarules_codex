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

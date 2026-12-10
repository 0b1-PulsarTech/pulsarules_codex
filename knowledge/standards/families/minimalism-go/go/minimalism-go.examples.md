Clause 3 - delete the dead symbol; an `unused` suppression only keeps code nothing calls.

Bad:

```go
//nolint:unused
func legacyFormat(value string) string { return strings.ToUpper(value) }

func Format(value string, unusedFlag bool) string { return strings.TrimSpace(value) }
```

Good:

```go
func Format(value string) string { return strings.TrimSpace(value) }
```

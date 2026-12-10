{{clauses "go-is-reference"}} - a Dart rule names the Go rule it follows.

```yaml
# bad: dart-errors diverges from Go with no counterpart and no reason
id: dart-errors
tags: [dart, errors]
```

```yaml
# good: the Go rule is named; a real divergence would sit in an exception set with its fact
id: dart-errors
tags: [dart, errors]
go_counterpart: errors
```

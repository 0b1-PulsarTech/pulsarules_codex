{{clauses "facade-contract-weak-connascence"}} - a facade contract takes a typed DTO, not positional arguments.

Bad:

```go
type Notifier interface{ Send(to, body string, urgent bool) error }
```

Good:

```go
type Message struct{ To, Body string }

type Notifier interface{ Send(message Message) error }
```

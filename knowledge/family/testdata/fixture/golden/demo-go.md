# Demo Go

> A fixture rule that mirrors the Go shape.

Applies to: any Go function that can fail.
The principle is stated in [[demo-go#result-form]].

{{define "when"}}
- A function returns an error.
{{end}}

{{define "must"}}
1. A function returns `(T, error)`, never panics.
   Past 3 results, name them.
2. A caller checks the error first: `if err != nil` right after the call.
   `errcheck` reports a dropped result. Write {{"{{"}}name}} to embed.
{{end}}

{{define "examples"}}
Clauses 1 and 2 - a result and its check.

```go
## not a heading inside a fence
func load() (Thing, error) { return Thing{}, nil }
```
{{end}}

{{define "forbidden"}}
- A `panic` to signal failure.
- A value used before its error is checked.
- A log line next to a returned error.
{{end}}

{{define "validation"}}
- [ ] Every function returns `(T, error)`.
{{end}}

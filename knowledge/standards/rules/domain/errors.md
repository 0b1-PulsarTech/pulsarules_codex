---
id: errors
name: Errors
description: Sentinel errors, %w wrapping across boundaries, a domain-error contract for transport status mapping; never pkg/errors, never string-matching.
tags:
    - go
    - errors
dependencies:
    - logging
linters:
    - errcheck
    - wrapcheck
    - staticcheck
    - forbidigo
analyzers:
    - golangci-lint
---

# Errors

> Sentinel errors, `%w` wrapping across boundaries, a domain-error contract for transport status
> mapping; never `pkg/errors`, never string-matching.

Applies to: any function that returns an error. Canonical reference: a domain-error type carrying
`Code()`/`StatusCode()`/`DetailMsg()`/`Unwrap()` (source repos name it `apperr`).

{{define "when"}}
- A function returns an error.
- Forwarding an error across a package boundary.
- Defining a sentinel error callers branch on.
- Creating a domain error that maps to an HTTP/gRPC status code.
- Writing a wrapped-error message that will be logged or displayed.
- Adding transport-level panic-recovery middleware/interceptor.
{{end}}

{{define "must"}}
1. Return `(T, error)` as the last value. `panic` only in `cmd/<app>/main.go` boot paths.
2. Wrap errors crossing a package boundary: `fmt.Errorf("action: %w", err)`. Lead with a verb
   (`get`, `insert`, `publish`), not "error while".
3. Define sentinels as exported vars (`var ErrNotFound = errors.New(...)`); compare with
   `errors.Is`/`errors.As`, never on `err.Error()` strings.
4. For HTTP/gRPC, return the domain-error type (`apperr.NotFound`, `apperr.Forbidden`,
   `apperr.Conflict`, `apperr.BadRequest`, `apperr.InternalError`) carrying a code and status. The
   use case returns it; transport middleware reads the code and renders the status. Map the wrapped
   error to its status with the Go 1.26 typed extraction `errors.AsType[statusCoder](err)` (a
   `statusCoder` interface, which embeds `error`, that the domain-error implements), not a manual `errors.As` + type switch.
   Never write an HTTP status from a use case. The permission gate's own sentinels are the one
   exception: map `access.ErrUnauthenticated` to 401 and `access.ErrForbidden` to 403 (gRPC
   `Unauthenticated` / `PermissionDenied`) with `errors.Is` before the `statusCoder` extraction.
5. Use `errors.Join` to fold multiple errors (e.g. rollback + primary).
6. Use `fmt.Errorf` + `errors.New` + `errors.Join`; never `github.com/pkg/errors`.
7. Error message text is fully lowercase, including acronyms (`http`, `json`, `id`), with no
   trailing punctuation.
8. A custom error type that wraps another error MUST implement `Unwrap() error` so `errors.Is`/
   `errors.As` see through it.
9. Error messages MUST be low-cardinality: variable data (ids, paths, user input) goes in
   structured `slog` attributes at the log site, never interpolated into the wrapped message text.
   `err.Error()` flows into the log line, and high-cardinality text destroys log grouping.
{{end}}

{{define "examples"}}
Clauses 1 to 4 - `(T, error)` last, a verb-led `%w` wrap, a sentinel compared with `errors.Is`.

Bad:

```go
func Get(id string) (*Thing, error) {
	thing, err := load(id)
	if err != nil && err.Error() == "not found" {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("error while loading: %v", err)
	}
	return thing, nil
}
```

Good:

```go
var ErrNotFound = errors.New("not found")

func Get(id string) (Thing, error) {
	thing, err := load(id)
	if errors.Is(err, ErrNotFound) {
		return Thing{}, apperr.NotFound("thing", id)
	}
	if err != nil {
		return Thing{}, fmt.Errorf("get thing: %w", err)
	}
	return thing, nil
}
```
{{end}}

{{define "forbidden"}}
- `(nil, nil)`-style soft failures instead of an error.
- `panic` in libraries; `recover()` to mask bugs. The only sanctioned `recover()` sites are a
  worker-supervisor boundary and transport-level panic-recovery middleware/interceptor (see
  [[concurrency]], [[rest-adapter]], [[grpc]]) - anywhere else it hides a bug.
- Comparing errors on `.Error()` strings.
- Writing an HTTP/gRPC status from inside a use case.
- `github.com/pkg/errors`.
- Logging an error and returning it (log or return; see [[logging]]).
- Interpolating ids/paths/user input into a wrapped error message instead of a structured
  `slog` attribute.
{{end}}

{{define "validation"}}
- [ ] All boundary-crossing errors wrapped with `%w` and an action-verb prefix.
- [ ] Sentinels compared via `errors.Is`/`errors.As`, not string match.
- [ ] Transport failures return the domain-error type; no status codes written from use cases.
- [ ] Status mapping uses `errors.AsType[statusCoder](err)`, not a manual `errors.As` + type switch.
- [ ] `errors.Join` used to fold multiple errors.
- [ ] No `pkg/errors`; no `panic` in libraries.
- [ ] Error message text is lowercase (including acronyms) with no trailing punctuation.
- [ ] A wrapping custom error type implements `Unwrap() error`.
- [ ] Error messages carry no variable data; ids/paths/input go in structured `slog` attributes.
- [ ] `recover()` appears only at a worker-supervisor boundary or transport panic-recovery
  middleware/interceptor.
{{end}}

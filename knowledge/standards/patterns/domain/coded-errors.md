---
id: coded-errors
name: Coded domain error
description: One base error type per domain with Is, Unwrap and a code, constructors per category, one table mapping the code to every transport, and one function per driver converting driver errors.
tags:
    - go
    - errors
dependencies:
    - errors
---

# Coded domain error

> A domain has one error type carrying a code and the wrapped cause. The code is the contract: a
> single table maps it to an HTTP status, a gRPC status and a database state, so no transport invents
> its own mapping. It is the concrete shape of [[errors#status-at-transport]]: the `*Error` implements the
> `statusCoder` interface by returning the table status for its code.

Applies to: a domain whose errors cross a transport or persistence boundary.

{{define "when"}}
- Defining the error type of a domain or module.
- Mapping domain errors to HTTP, gRPC or SQLSTATE.
- Converting a driver error into a domain error.
{{end}}

{{define "recipe"}}
```go
type Code uint8

const (
    CodeUnknown Code = iota
    CodeNotFound
    CodeConflict
    CodeInvalid
)

type Error struct {
    code  Code
    cause error
}

func (code Code) String() string {
    names := [...]string{"unknown", "not found", "conflict", "invalid"}
    if int(code) >= len(names) {
        return names[CodeUnknown]
    }
    return names[code]
}

func (err *Error) Error() string { return fmt.Sprintf("%s: %v", err.code, err.cause) }
func (err *Error) Unwrap() error { return err.cause }
func (err *Error) Is(target error) bool {
    other, ok := target.(*Error)
    return ok && other.code == err.code
}

var httpStatus = map[Code]int{
    CodeUnknown:  500,
    CodeNotFound: 404,
    CodeConflict: 409,
    CodeInvalid:  400,
}

type statusCoder interface {
    error
    StatusCode() int
}

func (err *Error) StatusCode() int { return httpStatus[err.code] }

func NewNotFound(cause error) *Error { return &Error{code: CodeNotFound, cause: cause} }

var ErrNotFound = NewNotFound(errors.New("resource"))
```

A sentinel is an `*Error` built with a code, so `errors.Is(err, ErrNotFound)` matches any `*Error`
of that code, whatever its cause. A sentinel made with `errors.New` would never match, because `Is`
compares codes only. `Error()` keeps the lowercase, low-cardinality text of [[errors#message-shape]]:
the code name plus the cause message, never a bare number or an id.

Bad, a string compared in the transport, so the mapping lives wherever someone wrote it:

```go
if err.Error() == "not found" {
    w.WriteHeader(404)
}
```

Good, the code decides, through the one table:

```go
if coder, ok := errors.AsType[statusCoder](err); ok {
    w.WriteHeader(coder.StatusCode())
}
```

Keep the code-to-transport table in one file; one function per driver (`wrapPostgresError`) turns a
driver error into an `*Error`, and every other layer only wraps with `%w`.
{{end}}

{{define "forbidden"}}
- A second base error type in the same domain, or a transport choosing its own status mapping.
- Matching on driver error strings outside the per-driver converter.
- A code with no entry in the transport table.
{{end}}

{{define "validation"}}
- [ ] One base type with `Is`, `Unwrap` and a code; one constructor per category.
- [ ] A single table maps each code to every transport.
- [ ] One converter per driver; no driver error leaks past it.
- [ ] Sentinels are `*Error` values with a code and, with the codes, live in the package's `errors.go`.
{{end}}

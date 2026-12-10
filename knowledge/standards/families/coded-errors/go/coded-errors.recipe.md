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

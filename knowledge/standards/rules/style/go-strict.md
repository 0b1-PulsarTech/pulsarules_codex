---
id: go-strict
name: Go strict profile
description: The stricter Go clauses of the strict profile - never else, never regexp, role files (ports.go, errors.go, models.go), interface assertions first, panic only in main, explicit DI binding, no generic names - plus the objective clauses of the owner's Go patterns.
tags:
    - go
    - style
    - strict
analyzers:
    - forbidden-import
    - file-role
    - assertion-position
enforced_by:
    "2": [forbidden-import]
    "3": [file-role]
    "5": [assertion-position]
---

# Go strict profile

> The stricter Go clauses of the strict profile. They sit on top of [[effective-go]], [[naming]],
> [[types]] and [[errors]]; none of them applies on the recommended profile.

Applies to: Go code in a project installed with the strict profile (`--layout strict`) and checked
with `--preset strict`. Precedence: with the strict profile installed, a go-strict clause wins
over the effective-go clause it names. Everywhere else the effective-go clause stands.

{{define "when"}}
- Writing or editing any `.go` file in a project on the strict profile.
- Creating a package, naming a directory, or splitting a package into files.
- Declaring an interface, a sentinel error, a request or response struct, or an interface assertion.
- Reaching for `else`, `regexp`, `panic` or a `util`-style name.
{{end}}

{{define "must"}}
1. Never `else`, closures included: return early, or assign the default value first and let the
   condition override it (`control-flow` with `forbid_else`). This replaces the soft clause of
   [[effective-go#early-return]], which tolerates an `else` over two genuinely different branches.
2. Never import `regexp` (`forbidden-import`). Parse and validate with `strings`, `strconv` and
   small generic `[T ~string]` helpers; an id such as `^[a-z0-9_][a-z0-9_-]{0,62}$` is a loop over
   runes. This replaces the soft [[effective-go#no-simple-regexp]] clause, which reserves `regexp` for real
   pattern matching.
3. A package of two or more non-test source files keeps its roles in fixed files (`file-role`):
   every interface the package consumes in `ports.go`, every sentinel `var Err... =
   errors.New(...)` in `errors.go`, every `*Request`, `*Response` or `*DTO` struct in `models.go`
   (never `dto.go`). A package with more than one large error category uses
   `<category>_errors.go`.
4. A port lives in the consuming package's `ports.go`, never in the implementer and never in a
   shared `interfaces/` package. This fixes where [[usecase-layout]] and [[types]] say the
   consumer declares it.
5. An interface assertion group `var _ Port = (*Adapter)(nil)` is the first declaration after the
   imports (`assertion-position`). Every adapter asserts the domain port it satisfies; an adapter
   serving two consumers asserts both.
6. `panic` appears only in the `main` package of a `cmd/` binary. The sole exception is a package
   initialization guard, with a one-line comment above it saying why. Never on a request, worker
   or sink path.
7. When a DI container resolves structurally (by method set), bind each interface to its concrete
   type explicitly through a small generic helper; never rely on the container guessing. The
   switch on a driver, provider or mode code lives in bootstrap only.
8. `New(...)` returns a struct with private fields and takes its required dependencies explicitly.
   Up to four are positional; past four, take a named `Deps` struct. CONFLICT with the owner's own
   pattern, which is positional throughout: the named struct wins once the list grows, because a
   long positional list is a flag-argument smell ([[flag-arguments]]).
9. Functional options (`type Option func(*T)`, `WithX`) carry only optional values and lists; plain
   flags are a bit enum, the [[bit-flag-enum]] pattern.
10. Variants chosen by data or configuration follow the [[strategy-set-registry]] pattern: built at
    composition time, never a package-level map and never a long `switch` in the domain. A fixed
    multi-step flow follows [[sealed-step-pipeline]], a per-execution engine follows [[engine-factory]].
11. A domain error follows the [[coded-errors]] pattern: one base type, one place that maps the code
    to every transport. Package names carry their role, see [[package-roles]].
12. A constant used by one function is declared inside that function.
13. No identifier and no directory is named `util`, `utils`, `helper`, `common` or
    `misc`, and no table variable is named `tt` (`forbidden-token`). Name the thing by its role.
14. No tool or vendor name appears in code, comments, docs or commit messages (`tool-reference`):
    the repository never says which assistant wrote it.
15. A magic number is a warning, not an info (`magic-number` severity on the strict preset).
16. A mockgen directive sits on the line directly above the interface it mocks; a test is named
    `TestType_Method` or `TestFunction`; fixtures are builders.
{{end}}

{{define "examples"}}
#### Clause 1 - no else: assign the default, let the condition override it.

Bad:

```go
import "strconv"

func label(count int) string {
	var out string
	if count > 0 {
		out = strconv.Itoa(count)
	} else {
		out = "none"
	}
	return out
}
```

Good:

```go
import "strconv"

func label(count int) string {
	out := "none"
	if count > 0 {
		out = strconv.Itoa(count)
	}
	return out
}
```

#### Clause 2 - no regexp: a loop over runes replaces the pattern.

Bad:

```go
import "regexp"

var idPattern = regexp.MustCompile(`^[a-z0-9_]+$`)

func validID(id string) bool {
	return idPattern.MatchString(id)
}
```

Good:

```go
func validID(id string) bool {
	for _, char := range id {
		isLower := char >= 'a' && char <= 'z'
		isDigit := char >= '0' && char <= '9'
		if !isLower && !isDigit && char != '_' {
			return false
		}
	}
	return id != ""
}
```

#### Clause 3 and 4 - role files: the port, the sentinel and the DTO each get their file.

Bad:

```go
// service.go
import "errors"

type Store interface{ Get(id string) (string, error) }

var ErrNotFound = errors.New("not found")

type GetRequest struct{ ID string }
```

Good:

```go
// ports.go
type Store interface{ Get(id string) (string, error) }
```

```go
// errors.go
import "errors"

var ErrNotFound = errors.New("not found")
```

```go
// models.go
type GetRequest struct{ ID string }
```

#### Clause 5 - the assertion group comes first after the imports.

Bad:

```go
import "io"

type Feed struct{}

func (Feed) Read([]byte) (int, error) { return 0, io.EOF }

var _ io.Reader = (*Feed)(nil)
```

Good:

```go
import "io"

var _ io.Reader = (*Feed)(nil)

type Feed struct{}

func (Feed) Read([]byte) (int, error) { return 0, io.EOF }
```

#### Clause 6 - a failure on a request path returns an error; panic stays in a cmd main.

Bad:

```go
func handle(payload []byte) {
	if len(payload) == 0 {
		panic("empty payload")
	}
}
```

Good:

```go
import "errors"

var errEmptyPayload = errors.New("empty payload")

func handle(payload []byte) error {
	if len(payload) == 0 {
		return errEmptyPayload
	}
	return nil
}
```

#### Clause 7 - bind the interface to its concrete type explicitly.

Bad:

```go
type Registry struct{ items map[string]any }

func (reg *Registry) Add(key string, value any) { reg.items[key] = value }

type Mailer interface{ Send(to string) error }

type smtpMailer struct{}

func (smtpMailer) Send(string) error { return nil }

func wire(reg *Registry) { reg.Add("mailer", smtpMailer{}) }
```

Good:

```go
type Registry struct{ items map[string]any }

func Bind[Port any](reg *Registry, key string, impl Port) {
	reg.items[key] = impl
}

type Mailer interface{ Send(to string) error }

type smtpMailer struct{}

func (smtpMailer) Send(string) error { return nil }

func wire(reg *Registry) { Bind[Mailer](reg, "mailer", smtpMailer{}) }
```

#### Clause 8 - up to four dependencies are positional, past four a Deps struct.

Bad:

```go
type Service struct{ repo, mail, clock, audit, cache any }

func New(repo, mail, clock, audit, cache any) *Service {
	return &Service{repo, mail, clock, audit, cache}
}
```

Good:

```go
type Deps struct{ Repo, Mail, Clock, Audit, Cache any }

type Service struct{ deps Deps }

func New(deps Deps) *Service { return &Service{deps: deps} }

type Reader struct{ repo, clock any }

func NewReader(repo, clock any) *Reader { return &Reader{repo: repo, clock: clock} }
```

#### Clause 12 - a constant used by one function lives inside it.

Bad:

```go
const maxRetries = 3

func retry(run func() error) error {
	var err error
	for range maxRetries {
		if err = run(); err == nil {
			return nil
		}
	}
	return err
}
```

Good:

```go
func retry(run func() error) error {
	const maxRetries = 3
	var err error
	for range maxRetries {
		if err = run(); err == nil {
			return nil
		}
	}
	return err
}
```

#### Clause 13 - no generic or `tt` names: name the thing by its role.

Bad:

```go
func commonName(tt struct{ Name string }) string {
	return tt.Name
}
```

Good:

```go
func displayName(testCase struct{ Name string }) string {
	return testCase.Name
}
```
{{end}}

{{define "forbidden"}}
- An `else` or `else if` anywhere, closures included.
- An import of `regexp` in non-test code.
- An interface outside `ports.go`, a sentinel outside `errors.go`, a request, response or DTO struct
  outside `models.go`, in a package of two or more source files.
- A `var _ Port = ...` group below other declarations.
- A `panic` outside a `cmd/` main package and a one-line-commented initialization guard.
- A package-level registry map or a driver `switch` in the domain ([[strategy-set-registry]]).
- A `util`, `utils`, `helper`, `common` or `misc` package or directory, or a `tt` loop variable.
{{end}}

{{define "validation"}}
- [ ] No `else` and no `regexp` import in the changed files.
- [ ] Ports, sentinels and DTO structs sit in `ports.go`, `errors.go` and `models.go`.
- [ ] Each adapter's assertion group comes first after the imports and names the domain port.
- [ ] `panic` only in a `cmd/` main or a commented initialization guard.
- [ ] `pulsarules_cli governance --preset strict` reports no `forbidden-import`, `file-role` or
  `assertion-position` finding on the changed files.
{{end}}

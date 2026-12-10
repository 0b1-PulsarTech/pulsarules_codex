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

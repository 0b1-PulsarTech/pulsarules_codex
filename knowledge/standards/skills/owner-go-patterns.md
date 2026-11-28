---
id: owner-go-patterns
name: Owner Go patterns
---

This skill applies only when the project is on the strict profile or preset; on any other project
ignore it. Owner Go patterns is the strict-profile layer on top of go-style: where a go-strict clause is
stricter than an effective-go clause, the go-strict clause applies. Reach for it when you write,
name, split or review any Go file in a project on the strict preset: it fixes the role files of a
package (`ports.go`, `errors.go`, `models.go`), the position of the interface assertion, the bans
on `else`, `regexp` and stray `panic`, and the shape of errors, enums, registries and flows. It
does not replace go-style, errors-logging or code-placement; it sharpens them.

Three clauses are worth knowing before the rules below. Required dependencies are explicit: up to
four positional, past four a named `Deps` struct, which is a deliberate departure from a purely
positional style. A DI container that resolves structurally still gets every interface bound to
its concrete type by hand. A `panic` lives only in a `cmd/` main package or a commented
initialization guard.

Patterns the strict profile leans on: Strategy plus a Set registry ([[strategy-set-registry]]), a
sealed step pipeline ([[sealed-step-pipeline]]), an engine factory ([[engine-factory]]), a coded
base error type ([[coded-errors]]), a bit-flag enum ([[bit-flag-enum]]), and role-suffixed package
names ([[package-roles]]). The go-strict rule names each of them.

A package named for its role carries its role files side by side. Bad, everything in one file:

```go
// orderserv/orderserv.go
import "errors"

type Order struct{ ID string }

type Store interface{ Find(id string) (Order, error) }

var ErrNotFound = errors.New("order not found")

type FindRequest struct{ ID string }
```

Good, each declaration in its role file:

```go
// orderserv/ports.go
type Store interface{ Find(id string) (Order, error) }

// orderserv/errors.go
import "errors"

var ErrNotFound = errors.New("order not found")

// orderserv/models.go
type Order struct{ ID string }

type FindRequest struct{ ID string }
```

The rules below are the composed go-strict, package-roles, naming, types, errors and dependency-injection rules and the patterns above.

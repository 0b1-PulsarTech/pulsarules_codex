---
family: go-strict
languages: [go]
---

# Go strict profile family

## Applies to

Applies to: Go code in a project installed with the strict profile (`--layout strict`) and checked
with `--preset strict`. Precedence: with the strict profile installed, a go-strict clause wins
over the effective-go clause it names. Everywhere else the effective-go clause stands.

## Clauses

### no-else

Never `else`, closures included: return early, or assign the default value first and let the
condition override it (`control-flow` with `forbid_else`). This replaces the soft clause of
[[effective-go#early-return]], which tolerates an `else` over two genuinely different branches.

- Forbidden: An `else` or `else if` anywhere, closures included.

### no-regexp-import

Never import `regexp` (`forbidden-import`). Parse and validate with `strings`, `strconv` and
small generic `[T ~string]` helpers; an id such as `^[a-z0-9_][a-z0-9_-]{0,62}$` is a loop over
runes. This replaces the soft [[effective-go#no-simple-regexp]] clause, which reserves `regexp` for real
pattern matching.

- Forbidden: An import of `regexp` in non-test code.

- Check: No `else` and no `regexp` import in the changed files.

### role-files

A package of two or more non-test source files keeps its roles in fixed files (`file-role`):
every interface the package consumes in `ports.go`, every sentinel `var Err... =
errors.New(...)` in `errors.go`, every `*Request`, `*Response` or `*DTO` struct in `models.go`
(never `dto.go`). A package with more than one large error category uses
`<category>_errors.go`. An interface marked `//goverter:converter` is a mapping spec, not a port:
it stays in `converter.go`.

- Forbidden: An interface outside `ports.go`, a sentinel outside `errors.go`, a request, response or DTO struct
  outside `models.go`, in a package of two or more source files.

- Check: Ports, sentinels and DTO structs sit in `ports.go`, `errors.go` and `models.go`.

### port-in-consumer

A port lives in the consuming package's `ports.go`, never in the implementer and never in a
shared `interfaces/` package. This fixes where [[usecase-layout]] and [[types]] say the
consumer declares it.

### assertion-group-first

An interface assertion group `var _ Port = (*Adapter)(nil)` is the first declaration after the
imports (`assertion-position`). Every adapter asserts the domain port it satisfies; an adapter
serving two consumers asserts both.

- Forbidden: A `var _ Port = ...` group below other declarations.

- Check: Each adapter's assertion group comes first after the imports and names the domain port.

### panic-only-in-main

`panic` appears only in the `main` package of a `cmd/` binary. The sole exception is a package
initialization guard, with a one-line comment above it saying why. Never on a request, worker
or sink path.

- Forbidden: A `panic` outside a `cmd/` main package and a one-line-commented initialization guard.

- Check: `panic` only in a `cmd/` main or a commented initialization guard.

### bind-interfaces-explicitly

When a DI container resolves structurally (by method set), bind each interface to its concrete
type explicitly through a small generic helper; never rely on the container guessing. The
switch on a driver, provider or mode code lives in bootstrap only.

### constructor-returns-struct

`New(...)` returns a struct with private fields and takes its required dependencies explicitly.
Up to four are positional; past four, take a named `Deps` struct. CONFLICT with the owner's own
pattern, which is positional throughout: the named struct wins once the list grows, because a
long positional list is a flag-argument smell ([[flag-arguments]]).

### functional-options-optional-only

Functional options (`type Option func(*T)`, `WithX`) carry only optional values and lists; plain
flags are a bit enum, the [[bit-flag-enum]] pattern.

### variants-via-registry

Variants chosen by data or configuration follow the [[strategy-set-registry]] pattern: built at
 composition time, never a package-level map and never a long `switch` in the domain. A fixed
 multi-step flow follows [[sealed-step-pipeline]], a per-execution engine follows [[engine-factory]].

- Forbidden: A package-level registry map or a driver `switch` in the domain ([[strategy-set-registry]]).

### coded-domain-error

A domain error follows the [[coded-errors]] pattern: one base type, one place that maps the code
 to every transport. Package names carry their role, see [[package-roles]].

### single-use-constant

A constant used by one function is declared inside that function.

### no-generic-names

No identifier and no directory is named `util`, `utils`, `helper`, `common` or
 `misc`, and no table variable is named `tt` (`forbidden-token`). Name the thing by its role.

- Forbidden: A `util`, `utils`, `helper`, `common` or `misc` package or directory, or a `tt` loop variable.

### no-tool-names

No tool or vendor name appears in code, comments, docs or commit messages (`tool-reference`):
 the repository never says which assistant wrote it.

### magic-number-warning

A magic number is a warning, not an info (`magic-number` severity on the strict preset).

- Check: `pulsarules_cli governance --preset strict` reports no `forbidden-import`, `file-role` or
  `assertion-position` finding on the changed files.

### mockgen-directive-placement

A mockgen directive sits on the line directly above the interface it mocks; a test is named
 `TestType_Method` or `TestFunction`; fixtures are builders.

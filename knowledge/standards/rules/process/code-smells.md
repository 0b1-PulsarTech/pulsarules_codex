---
id: code-smells
name: Code smells and their remedies
description: A catalog of code smells that must trigger a refactor before new behavior is layered on, each tied to its Go remedy and the linter that catches it - long function, deep nesting, high complexity, duplication, repeated switch, long parameter list, primitive obsession, global state, dead code.
tags:
    - go
    - refactoring
linters:
    - funlen
    - cyclop
    - nestif
    - unparam
    - dupl
    - goconst
analyzers:
    - control-flow
    - complexity
    - magic-number
    - golangci-lint
    - package-level-var
    - cross-package-clone
enforced_by:
    "4": [package-level-var]
    "6": [cross-package-clone]
---

# Code smells and their remedies

> A code smell is a surface symptom of a deeper design problem. When one appears, refactor it away
> before adding behavior on top - a smell layered under a feature compounds. Each smell below maps to
> a concrete Go remedy and the linter that flags it, so "this needs a refactor" is an objective call,
> not a taste argument.

Applies to: spotting and clearing structural debt. This rule is the trigger list for the
[[refactoring]] workflow; remedies route into [[effective-go]], [[types]], [[module-boundaries]], and
[[design-patterns]].

{{define "when"}}
- A function/file trips `funlen`/`cyclop`/`nestif`/`dupl`.
- Touching code that is hard to read or change before adding to it.
- Reviewing a diff for structural debt.
{{end}}

{{define "catalog"}}
| Smell                | Symptom                                | Remedy                                                       | Catch               |
|----------------------|----------------------------------------|--------------------------------------------------------------|---------------------|
| Long function        | a function past ~80 lines              | extract a named helper per sub-step                          | `funlen`            |
| Deep nesting         | arrow-shaped `if/for`                  | invert to guard clauses / early return                       | `nestif`            |
| High complexity      | too many branches in one func          | decompose the conditional; split the func                    | `cyclop`            |
| Duplicated code      | the same body in 3+ sites              | extract one shared function                                  | `dupl`              |
| Magic value          | a repeated literal                     | a named constant                                             | `goconst`           |
| Repeated switch      | the same type-switch in many sites     | Strategy + typed Registry (see [[design-patterns]])          | review/`dupl`       |
| Long parameter list  | many positional args                   | a named parameter struct (see [[flag-arguments]], [[types]]) | review              |
| Dead code            | unused symbol / commented-out block    | delete it; VCS remembers (see [[minimalism]])                | `unused`, `unparam` |
| Primitive obsession  | bare `string`/`int` for a domain value | a domain type with a validating constructor (see [[types]])  | review              |
| Global state         | a package-level `var`                  | make it a field of a constructor-built value or a parameter (see [[startup]]) | `package-level-var` |
{{end}}

{{define "must"}}
1. When a smell with a linter is present, the linter failure is the trigger - clear it rather than
   suppressing it with `//nolint`.
2. Apply the listed remedy, not a local patch: a repeated switch becomes a Strategy+Registry; a data
   clump becomes a named struct; primitive obsession becomes a domain type.
3. Clear the smell as a behavior-preserving step before the feature change that exposed it, in its own
   commit (see [[refactoring]]).
4. No package-level `var`, mutable or not (`package-level-var`). Exempt: sentinel errors
   (`errors.New` and `fmt.Errorf` values, typed `Err*` sentinels (a composite literal of an
   `*Err`/`*Error` type, an `Err`-named constructor call, or a call with simple arguments to an exported
   function of another package of the same module that returns `error` or an `*Err`/`*Error` type), re-exported `pkg.Err*` sentinels
   `var ErrX = pkg.ErrY`), `//go:embed` variables, compile-time assertions `var _ I = T{}`, test
   variables assigned in `TestMain`, and an enum group (a parenthesised `var ( ... )` of two or more
   constant-argument calls to one callee, plus the one-name definition var that is their receiver; a
   single `X = recv.M(<constants>)` on a constant definition var counts too). Every other
   package-level var becomes a constructor-built value, a field, or a parameter.
5. Review-only smells (feature envy, repeated switch, primitive obsession) still count - name them in
   review even though no linter fires.
6. A helper body copied into 3 or more packages (`cross-package-clone`, 4+ statements) moves into one
   shared package that every site imports; a copy per package is the same defect `dupl` finds, spread
   past the linter's one-package view. Skip `Error()`, `String()`, `main` and `init`, and list a
   deliberate copy in the analyzer's `allow` param.
7. After the local fixes land, zoom out one level: sweep every file and function the change touched
   for the same shape - naming, error wrapping, guard-clause style - so the diff reads as one hand.
{{end}}

{{define "examples"}}
Clauses 2 and 4 - a package-level var becomes a constructor-built field, and primitive obsession
becomes a domain type.

Bad:

```go
var cache = map[string]string{}

func lookup(userID string) string { return cache[userID] }
```

Good:

```go
type UserID string

type Directory struct{ names map[UserID]string }

func NewDirectory() *Directory { return &Directory{names: map[UserID]string{}} }

func (directory *Directory) Lookup(id UserID) string { return directory.names[id] }
```
{{end}}

{{define "forbidden"}}
- Suppressing a smell's linter with `//nolint` instead of refactoring.
- Layering new behavior on top of a known smell instead of clearing it first.
- "Fixing" a duplicated/repeated-switch smell by copying the patch into every site.
- A package-level `var`, mutable or not, that is not a sentinel error (or re-export), an embed, an
  assertion, a `TestMain` test var, or an enum group (a `var ( ... )` of two or more
  constant-argument calls to one callee, plus the one-name definition var that is their receiver),
  or an enum handle (`X = recv.M(<constants>)` where `recv` is a same-file `pkg.F(<constants>)`
  var).
- Copying a helper into a new package instead of importing the one that already exists.
- Mixing a behavior change into a refactor commit.
- A "refactor" with no tests green between steps.
- Stopping at the first fixed spot while sibling files/functions the change touched keep the old
  naming, error-wrapping, or guard-clause shape.
{{end}}

{{define "validation"}}
- [ ] Smell-linter failures (`funlen`/`cyclop`/`nestif`/`dupl`/`goconst`) cleared, not suppressed.
- [ ] No package-level `var` outside the exempt set (sentinel error, `//go:embed`, `var _ I = T{}`,
  `TestMain` test var, enum group or enum handle of constant-argument calls).
- [ ] No helper body is copied across 3 or more packages (`cross-package-clone` is clean).
- [ ] The catalog's remedy applied (Strategy/Registry, named struct, domain type, extraction).
- [ ] The refactor landed before the feature, in its own commit.
- [ ] One hat per edit; no refactor mixed with a behavior change.
- [ ] Tests green (`-race`) between every step.
- [ ] Review-only smells called out even without a linter hit.
- [ ] Every file/function the change touched was swept for the same naming, error-wrapping, and
  guard-clause shape.
{{end}}

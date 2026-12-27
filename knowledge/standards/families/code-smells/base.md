---
family: code-smells
languages: [go]
---

# Code smells family

## Applies to

Applies to: spotting and clearing structural debt. This rule is the trigger list for the
[[refactoring]] workflow; remedies route into [[effective-go]], [[types]], [[module-boundaries]], and
[[design-patterns]].

## Clauses

### linter-failure-is-trigger

When a smell with a linter is present, the linter failure is the trigger - clear it rather than
suppressing it with `//nolint`.

### apply-listed-remedy

Apply the listed remedy, not a local patch: a repeated switch becomes a Strategy+Registry; a data
clump becomes a named struct; primitive obsession becomes a domain type.

### refactor-before-feature

Clear the smell as a behavior-preserving step before the feature change that exposed it, in its own
commit (see [[refactoring]]).

### no-package-level-var

No package-level `var`, mutable or not (`package-level-var`). Exempt: sentinel errors
(`errors.New` and `fmt.Errorf` values, typed `Err*` sentinels (a composite literal of an
`*Err`/`*Error` type, an `Err`-named constructor call, or a call with simple arguments to an exported
function of another package of the same module that returns `error` or an `*Err`/`*Error` type), re-exported `pkg.Err*` sentinels
`var ErrX = pkg.ErrY`), `//go:embed` variables, compile-time assertions `var _ I = T{}`, a logger built
by `slog.New`, `slog.With`, `slog.Default` or `log.New`, test
variables assigned in `TestMain`, and an enum group (a parenthesised `var ( ... )` of two or more
constant-argument calls to one callee, plus the one-name definition var that is their receiver; a
single `X = recv.M(<constants>)` on a constant definition var counts too). Every other
package-level var becomes a constructor-built value, a field, or a parameter: state that changes
lives in an object created once at startup and injected.

### name-review-only-smells

Review-only smells (feature envy, repeated switch, primitive obsession) still count - name them in
review even though no linter fires.

### cross-package-clone

A function body copied into 2 or more units (a package in Go, a file elsewhere) moves into one shared
home that every site imports (`cross-package-clone`, 8+ words; test helpers count from 3 units). A
body that uses its own unit's names, a method and a name the framework dictates are not copies. List a
deliberate copy in the analyzer's `allow` param.

### sweep-touched-files

After the local fixes land, zoom out one level: sweep every file and function the change touched
for the same shape - naming, error wrapping, guard-clause style - so the diff reads as one hand.

### tests-green-between-steps

Never call a change a refactor unless the tests ran green (`-race`) after every step.

## Catalog

| Smell                | Symptom                                | Remedy                                                       | Catch               |
|----------------------|----------------------------------------|--------------------------------------------------------------|---------------------|
| Long function        | a function past ~80 lines              | extract a named helper per sub-step                          | `complexity`         |
| Deep nesting         | arrow-shaped `if/for`                  | invert to guard clauses / early return                       | `nestif`            |
| High complexity      | too many branches in one func          | decompose the conditional; split the func                    | `complexity`         |
| Duplicated code      | the same body in 3+ sites              | extract one shared function                                  | `dupl`              |
| Magic value          | a repeated literal                     | a named constant                                             | `goconst`           |
| Repeated switch      | the same type-switch in many sites     | Strategy + typed Registry (see [[design-patterns]])          | review/`dupl`       |
| Long parameter list  | many positional args                   | a named parameter struct (see [[flag-arguments]], [[types]]) | `complexity`        |
| Dead code            | unused symbol / commented-out block    | delete it; VCS remembers (see [[minimalism]])                | `unused`, `unparam` |
| Primitive obsession  | bare `string`/`int` for a domain value | a domain type with a validating constructor (see [[types]])  | review              |
| Global state         | a package-level `var`                  | make it a field of a constructor-built value or a parameter (see [[startup]]) | `package-level-var` |

---
id: effective-go
target: rules/style/effective-go.md
group: effective-go
name: Effective Go subset
description: The enforceable Effective Go / Code Review Comments baseline every Go file must meet.
references:
    - effective-go
    - code-review-comments
    - go-stdlib
tags:
    - go
    - style
linters:
    - gofumpt
    - goimports
    - golines
    - govet
    - nestif
    - nakedret
    - modernize
    - predeclared
    - forbidigo
analyzers:
    - doc-comment
    - body-header-comment
    - too-many-results
    - ungrouped-interfaces
    - package-level-var
    - shadowing
    - stray-output
    - map-order-leak
    - type-escape
    - mixed-receivers
judgment: [infer-generics]
enforced_by:
    "any-spelling": ["golangci-lint:modernize"]
    "comment-checks": [body-header-comment, doc-comment]
    "deterministic-output": [map-order-leak]
    "early-return": [control-flow, complexity]
    "few-results": [too-many-results]
    "format": [formatter-drift]
    "grouped-interfaces": [ungrouped-interfaces]
    "no-print": [stray-output]
    "no-shadow-naked": [shadowing]
    "no-top-level-state": [package-level-var]
    "receivers": [mixed-receivers]
---

# Effective Go subset

> The enforceable Effective Go / Code Review Comments baseline every Go file must meet.

## Words

- scope: all Go code. Canonical references: [Effective Go](https://go.dev/doc/effective_go), [Go Code Review Comments](https://go.dev/wiki/CodeReviewComments). Target Go version: track the newest stable the module pins (source repos use `go 1.27`)
- formatter: the project formatter (gofumpt + goimports + golines)
- newest_scope: stdlib
- newest: `slices`/`maps`/`cmp`, `errors.Join`, `min`/`max`/`clear`, `for range int`, `iter.Seq` (range-over-func), typed atomics, generic type aliases, `cmp.Or(flagValue, envValue, defaultValue)` for a first-non-zero fallback chain, `strings.CutLast`/`bytes.CutLast` for a last-separator split, and the standard library's `uuid` package (`uuid.NewV7` for a time-ordered id)
- regexp: `regexp`
- stringops: the `strings` stdlib (prefix/suffix/contains/split/trim/case) or a small generic `[T ~string]` helper shared in a `pkg/strutils`-style package
- zeroes: `0`, `""`, `false`, a nil slice/map
- nullable: `*T`
- empty_list: an explicit empty slice (`[]T{}` or a mapped result)
- nil_list: nil
- result_struct: a named result of an anonymous struct, or a named struct type when reused
- top_forbid: A package-level var outside the exempt set
- print: `fmt.Println`/`log.Println`
- unordered: a map or a set
- order_fix: sort the collected keys or values before they reach a result, a writer or a hash (`slices.Sorted(maps.Keys(index))`)
- leak: A slice built by ranging a map and returned, written or hashed unsorted

## Applies to

## When

- Writing or editing any `.go` file.
- Choosing control-flow shape, result and interface shape, or stdlib idioms.
- Deciding whether to hand-roll something the stdlib already provides.

## Clauses

### format

Forbidden: Hand-formatting code or bypassing the formatter.

### early-return

Fact: `else` is fine when both branches do genuinely different work; when one branch only holds a default that a condition overrides, assign the default value directly and drop the `else`.
The strict tier tightens this to no `else` at all, see [[go-strict]].
Forbidden: Deep nesting where an early return flattens it; functions past ~80 lines without justification.
Check: Functions under ~80 lines, complexity under ~15; early returns used.

### file-size

See: [[source-files]] clause 1

### dead-code

See: [[minimalism-go]] clause 3

### comment-checks

### newest-feature

Fact: Prefer `slices.Equal` over hand-rolled comparison.
`cmp.Or` evaluates every argument before the call, so keep an `if` chain where a fallback is expensive or has a side effect.
A `uuid` value is a raw scalar and crosses a boundary wrapped in a named type (see [[types#domain-scalars]]).
Target the module's pinned Go version.
Forbidden: Re-implementing what the stdlib already does (`slices.Equal`, `min`/`max`, `iter.Seq`).
Check: Newest fitting stdlib used; no hand-rolled equivalents.

### receivers

### any-spelling

### no-untyped

N/A: Go's `any` is a checked type, not a switch-off of the checker; `map[string]any` stays at the raw edge by [[types#named-structs]].

### compile-assert

### no-shadow-naked

Fact: Shadowing `err` or `ctx` is the usual case (govet `shadow`); no naked returns in long functions.

### infer-generics

Fact: Write `route.GET(reg, "/me", h.GetMe)`, not `route.GET[struct{}, OperatorResponse](reg, "/me", h.GetMe)`.
Forbidden: Spelling out generic type parameters the compiler can infer from an argument.
Check: Inferable generic type params omitted.

### no-simple-regexp

Fact: The strict tier tightens this to no `regexp` import at all, see [[go-strict]].
Forbidden: `regexp` for simple string work the `strings` stdlib or a generic `[T ~string]` helper covers.
Check: No `regexp` for simple string work (use `strings` or a generic `[T ~string]` helper).

### optional-zero

Fact: A partial-update payload and a tri-state flag are the cases that earn a pointer.
Optionality alone does not: it costs every reader a nil check, every writer an allocation, and turns a missing value into a panic instead of a harmless default.
Forbidden: `*T` for an optional field or parameter whose zero value already means "absent".
Check: Optional values carry the zero value, not `*T`, unless "unset" must differ from zero.

### json-empty-list

Fact: The nil-slice zero value is right in general and wrong on a REST `Output` DTO: `encoding/json` serialises a nil slice as `null`, not `[]`, surprising a consumer expecting an array.
Forbidden: A nil slice field left unset on a REST `Output` DTO, serialising as `null` instead of `[]`.
Check: Output DTO slice fields crossing a JSON boundary are initialised explicitly, not left nil.

### promoted-field

### few-results

Fact: `too-many-results` also flags func types, interface methods and func literals; a named result struct means a new value is not a signature break.
Forbidden: A function with 4 or more results; return a named result of an anonymous struct, or a named struct type when reused.
Check: No function returns more than 3 results.

### grouped-interfaces

### no-top-level-state

Override: No package-level var outside the exempt set: sentinel errors and re-exported `pkg.Err*` sentinels (`var ErrX = pkg.ErrY`), `//go:embed`, `var _ I = (*T)(nil)` / `T{}` assertions, a logger built by `slog.New`, `slog.With`, `slog.Default` or `log.New`, TestMain-assigned test vars, and enum groups: a `var ( ... )` of two or more constant-argument calls to one callee, plus the constant definition var they are called on, and enum handles: `X = recv.M(<constants>)` on a same-file constant definition var, any number of them, no group needed (`package-level-var`; policy: [[code-smells]]).
Why: Go states the closed exempt set of its `package-level-var` analyzer, not the shared wording.

### no-print

### await-owned

N/A: A goroutine is owned by its spawner under [[concurrency]]: a `go` statement carries a `ctx.Done()` exit and an `errgroup` or `WaitGroup` owner.

### deterministic-output

Fact: `map-order-leak` flags values appended from a range over a map that reach a result or writer with no sort.

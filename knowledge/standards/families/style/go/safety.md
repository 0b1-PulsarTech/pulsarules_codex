---
id: safety
target: rules/style/safety.md
group: safety
name: Safety - nil interfaces, loop defers, slice aliasing, retained substrings, integer truncation
description: Five classic Go footguns - a typed nil pointer boxed into an interface reading as non-nil, a defer inside a loop body waiting for the function instead of the iteration, append silently reusing a shared backing array, a retained substring pinning the whole buffer it was cut from, and a narrowing integer conversion truncating without a bounds check.
tags:
    - go
    - style
linters:
    - gosec
    - modernize
analyzers:
    - golangci-lint
    - loop-defer
    - unclosed-resource
enforced_by:
    "close-what-you-open": [unclosed-resource]
    "loop-defer": [loop-defer]
    "narrowing": ["golangci-lint:gosec"]
---

# Safety - nil interfaces, loop defers, slice aliasing, retained substrings, integer truncation

> A typed nil pointer boxed into an interface is not `== nil`; a `defer` inside a loop body waits
> for the function to return, not the iteration to end; `append` can silently overwrite a slice's
> shared backing array; a retained substring keeps the entire buffer it was cut from alive; and a
> narrowing integer conversion truncates without complaint. None of these are syntax errors - each
> compiles clean and ships a binary that misbehaves on the right input.

## Words

- scope: returning a pointer type through an `error`/interface return, deferring inside a `for`/`range` loop body, handing a derived slice to code that appends, retaining a substring past its source buffer, and narrowing integer conversions
- alias_forbid: Appending to a slice taken from another slice without clipping its capacity, where the original slice's tail must not be overwritten
- alias_check: A slice handed to appending code is clipped with `slices.Clip` wherever the original's tail must survive, and left unclipped only where reusing the capacity is the stated intent.

## Applies to

## When

- Returning a pointer-receiver type through an `error`- or interface-typed return value.
- Writing a `defer` statement inside a `for`/`range` loop body.
- Slicing a value out of another slice and handing it to code that appends.
- Keeping a substring or sub-slice of a large buffer alive after the buffer's own use ends.
- Converting an integer to a narrower type (`int64`->`int32`, `int`->`int8`, `uint`->`int`, etc).

## Clauses

### typed-nil

### loop-defer

### close-what-you-open

Fact: `defer file.Close()` right after the error check of the open.

### no-live-view

Override: When handing a slice derived from another slice to code that appends and the original's tail must survive, clip its capacity with `slices.Clip(values)` (exactly `values[:len(values):len(values)]`, nilness preserved) so the append allocates a new backing array instead of overwriting the shared tail.
Clipping buys that safety with an allocation, so it is a per-call-site decision, not a blanket rewrite: where reusing the existing capacity is the deliberate intent - a pooled buffer, scratch space a hot path appends into - leave the slice unclipped and make the shared ownership explicit where the slices are handed over.
Why: Go's aliasing hazard is `append` over a shared backing array, so the clause states `slices.Clip` instead of a read-only view.

### retained-substring

### narrowing

Fact: Never convert on the assumption the value already fits the narrower type; `gosec` rule `G115` reports it.

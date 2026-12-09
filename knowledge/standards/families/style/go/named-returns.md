---
id: named-returns
target: rules/style/named-returns.md
group: named-returns
name: Named results - when to name them, and how to assign them
description: Name a function's results when a defer reads or writes them, when two results share a type, or when the signature alone would not say what comes back - and never re-bind a parameter or a named result with := when var plus = says it plainly.
references:
    - effective-go
    - code-review-comments
tags:
    - go
    - style
linters:
    - nakedret
analyzers:
    - named-returns
    - shadowing
enforced_by:
    "naked-return": ["golangci-lint:nakedret"]
    "redeclare": [shadowing]
    "same-type-results": [named-returns]
---

# Named results - when to name them, and how to assign them

> A named result is documentation the compiler keeps honest, and the only handle a `defer` has on
> what the function returns. Name results when they carry that weight - not to save a `var` in the
> body, and never so a `return` can go naked in a long function.

## Words

- scope: designing a function or method signature, and to any `:=` that names a parameter or a result. Pairs with [[effective-go]] (no naked returns in long functions) and [[transactions]] (the commit/rollback defer keyed on the named error)
- named_ex: `(min, max int)`, `(host, port string)`, `(width, height int)`

## Applies to

## When

- Choosing a function or method signature that returns more than one value.
- Adding a `defer` that must inspect or replace what the function returns.
- Writing a `:=` whose left side names a parameter, a receiver, or a named result.

## Clauses

### defer-results

### same-type-results

Fact: The type no longer tells them apart, so only the name does, and a caller reading the signature must not have to guess the order.
Forbidden: Two or more unnamed results of the same type, where only order tells them apart.
Check: No two unnamed results share a type; the ambiguous ones carry names.

### api-result-names

### redeclare

### naked-return

### accumulator

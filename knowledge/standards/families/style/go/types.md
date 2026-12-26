---
id: types
target: rules/style/types.md
group: types
name: Types & interfaces
description: Named structs at boundaries, consumer-declared small interfaces, accept interfaces / return concretes.
tags:
    - go
    - style
linters:
    - ireturn
    - interfacebloat
    - stylecheck
analyzers:
    - golangci-lint
    - field-chain-compare
    - field-shape
    - loose-dict
enforced_by:
    "field-groups": [field-shape]
    "ireturn": ["golangci-lint:ireturn"]
    "named-structs": [loose-dict]
    "whole-compare": [field-chain-compare]
---

# Types & interfaces

> Named structs at boundaries, consumer-declared small interfaces, accept interfaces / return
> concretes.

## Words

- scope: type declarations and interface design
- naming_rule: naming
- typed: a named struct
- raw_map: `map[string]any`
- shape: struct
- reuse: embed or reuse it
- unit: package
- members: method
- interfaces: interfaces
- values: structs
- variants: typed string enums with explicit transitions
- not_variants: an FSM or state object
- variants_check: typed string enums with explicit transitions
- inherit: behavioral inheritance or embedding
- named: a named type (`type UserID string`, with a validating constructor where the value has invariants)
- bare: primitive
- money: minor-unit `int64` (see [[proposal-window]])
- whole: a comparable struct with `==`/`!=` against a complete expected value (`got != want`)
- chain_ops: `||` or `&&`

## Applies to

## When

- Choosing between a named struct and `map[string]any` at a boundary.
- Declaring an interface a service depends on.
- Designing return types from public functions.
- Placing a type parameter: on the type, on a package-level function, or on a method.

## Clauses

### named-structs

### consumer-ports

Fact: Name the port per [[naming#port-names]]; keep interfaces small (`interfacebloat` enforces a method cap).
Forbidden: A fat interface exported from the implementor.

### ireturn

### closed-variants

Fact: Every `switch` over the set is exhaustive; the `exhaustive` linter checks it.

### composition

Check: Typed enums over FSM objects; composition over behavioral inheritance.

### domain-scalars

Fact: Generate an identifier's underlying value with the standard library's `uuid` package (`uuid.NewV7` when the id should sort by creation time), not a third-party dependency; the named type still wraps it.
Forbidden: A recurring field group passed loose instead of a named struct (data clump).
Forbidden: A third-party UUID dependency where the standard library's `uuid` package covers the need.
Check: Ids come from the stdlib `uuid` package, wrapped in a named type.

### field-groups

Check: One named struct per field group (`field-shape`).

### generic-params

### generic-methods

### whole-compare

Fact: A struct is comparable when no field holds a slice, map or func, and a pointer field compares by address; a field chain silently skips the fields it forgot, and every new field is one more it forgets.
When only some fields define equality, put those fields in their own named comparable struct (a key) and compare that.
`time.Time` holds a `*Location` and a monotonic reading, so normalise both sides first (`.UTC()`, or `.Round(0)` for a `time.Now()` value).
For a non-comparable struct, compare a key struct of its comparable fields plus `slices.Equal` for the rest (it treats nil and empty as equal); never `reflect.DeepEqual`.
Add no generic `assertEqual[T comparable]` helper: `!=` already is that helper.
Forbidden: `reflect.DeepEqual` for any comparison.
Check: Comparable structs are compared whole (times normalised first); no `reflect.DeepEqual`.

### immutable-values

N/A: Go has no value-type `const`: a struct passed by value is already a copy, and `const` holds scalars only.

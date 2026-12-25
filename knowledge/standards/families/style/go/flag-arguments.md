---
id: flag-arguments
target: rules/style/flag-arguments.md
group: flag-arguments
name: Function arguments - no flags, no output args, small arity
description: No boolean/flag parameters (split the function or take a typed enum), no output/mutating-pointer arguments (mutate the receiver instead), and a small argument count - past the `complexity` limit (5, or 4 on the strict preset) collapse the parameters into a named struct.
tags:
    - go
    - style
analyzers:
    - flag-parameter
    - variadic-index
judgment: [command-error-only]
enforced_by:
    "no-flag-param": [flag-parameter]
    "small-arity": [complexity]
    "no-variadic-index": [variadic-index]
---

# Function arguments - no flags, no output args, small arity

> A boolean parameter that selects behavior is two functions hiding in one - split it or pass a typed
> enum. An output argument the function writes through is a mutation in disguise - mutate the receiver
> or return the value. Keep the argument count small; past the `complexity` limit (5, or 4 on the strict
> preset), a named parameter struct reads better than a positional list and survives reordering.

## Words

- scope: designing a function or method signature. Pairs with [[types]] (named structs at boundaries) and [[module-boundaries]] (a parameter struct removes positional connascence)
- bool: `bool` (or other parameter)
- enum_param: a typed-string enum parameter
- out_param: a pointer
- param_object: a named parameter struct
- variadic: a variadic parameter
- variadic_ex: `opts[0]`, `names[1]`; `variadic-index`
- options: a named options struct
- cmd_result: `error`

## Applies to

## When

- Adding a parameter to a function or method.
- A signature close to the `complexity` parameter limit.
- Tempted to pass a `bool` that picks one of two behaviors.

## Clauses

### no-flag-param

Fact: If the variants share a body, the enum names each case (never a bare `true`/`false` at the call site).
Forbidden: Bare `true`/`false` literals at a call site standing in for a mode.
Check: No bare `true`/`false` mode literals at call sites.

### no-output-arg

Fact: A function mutates its own receiver or returns the new value; constructing-and-returning beats filling-in.
Check: No output arguments; functions mutate the receiver or return the value.

### small-arity

Fact: `complexity` reports it (see [[types#named-structs]]).
Forbidden: A long positional parameter list where a named struct belongs.
Check: Positional parameters within the `complexity` limit; larger sets use a named parameter struct.

### no-variadic-index

Fact: A position inside `...T` is an unnamed flag in disguise.
Check: No variadic parameter is indexed positionally; it is ranged over or replaced by an options struct.

### command-error-only

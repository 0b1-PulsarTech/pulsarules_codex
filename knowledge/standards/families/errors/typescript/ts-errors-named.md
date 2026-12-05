---
id: ts-errors-named
target: rules/domain/ts-errors-named.md
variant: named
name: Errors - TypeScript named result object
go_counterpart: errors
description: The result object { value, error } for a TypeScript or JavaScript project whose .pulsarules.yaml sets errors result_form to named; it replaces the positional tuple default of ts-errors.
tags:
    - typescript
    - errors
---

# Errors - TypeScript named result object

> A TypeScript or JavaScript project that sets `errors: {result_form: named}` returns the object
> `{ value, error }` from every function that can fail.

## Words

- named_form: the discriminated object `{ value: T; error: null } | { value: null; error: E }`
- positional: the positional tuple
- async_named: an async function returns it inside a `Promise` that resolves and does not reject
- named_check: `if (result.error !== null)`, then use `result.value`

## Applies to

Override: Applies to: TypeScript, JavaScript and Svelte script code on `errors.result_form: named`. These clauses win over [[ts-errors#result-form]]; the rest of that rule stands. Unset or `positional` keeps the default.
Why: A variant states when it applies and which clause of the main rule it replaces, not the shared preamble.

## When

- Writing or consuming a result in a TypeScript or JavaScript project on `errors.result_form: named`.

## Clauses

### named-result

### named-check

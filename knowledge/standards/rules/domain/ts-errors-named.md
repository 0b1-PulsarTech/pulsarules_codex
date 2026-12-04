---
id: ts-errors-named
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

Applies to: TypeScript, JavaScript and Svelte script code in a project installed with
`errors.result_form: named`. Precedence: with this rule installed, its clause wins over the tuple
wording of clause 1 in [[ts-errors]]; every other clause of that rule stands. A project that sets
nothing, or `positional`, keeps the tuple default.

{{define "when"}}
- Writing or consuming a result in a TypeScript or JavaScript project on `errors.result_form: named`.
{{end}}

{{define "must"}}
1. Return the discriminated object `{ value: T; error: null } | { value: null; error: E }` for
   every result, whatever its field count, never the positional tuple; an async function returns
   it inside a `Promise` that resolves and does not reject.
2. Narrow on the field by name: `if (result.error !== null)` before reading `result.value`.
{{end}}

{{define "examples"}}
Clauses 1 and 2 - the named object, narrowed by field name.

Bad:

```ts
type Loaded = readonly [User, null] | readonly [null, DomainError];

function describe(result: Loaded): string {
  const [user, error] = result;
  return error !== null ? error.code : user.name;
}
```

Good:

```ts
type Loaded = { value: User; error: null } | { value: null; error: DomainError };

function describe(result: Loaded): string {
  if (result.error !== null) {
    return result.error.code;
  }
  return result.value.name;
}
```
{{end}}

{{define "forbidden"}}
- A positional tuple result in a project on `errors.result_form: named`.
- Reading `result.value` with no preceding check of `result.error`.
{{end}}

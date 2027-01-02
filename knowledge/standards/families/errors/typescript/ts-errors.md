---
id: ts-errors
target: rules/domain/ts-errors.md
name: Errors - TypeScript result
go_counterpart: errors
description: A TypeScript or JavaScript function that can fail returns a result, a tuple with the error last, an object with value and error only past 3 results, and never throws or rejects to signal a recoverable failure; throw stays at boot and at a framework-mandated boundary. The TypeScript and JavaScript delivery counterpart to Go's (T, error); the error type is a closed set of domain errors.
tags:
    - typescript
    - errors
analyzers:
    - error-flow
    - error-message-shape
    - error-text-match
enforced_by:
    "raise-only-boot": [error-flow]
    "no-silent-swallow": [swallowed-error]
    "match-by-kind": [error-text-match]
    "message-shape": [error-message-shape]
---

# Errors - TypeScript result

> A TypeScript function that can fail returns a result, a tuple with the error last, like Go's
> `(T, error)`; it never throws or rejects to signal failure. `throw` stays at boot and at a
> framework-required boundary.

## Words

- lang: TypeScript
- subject: TypeScript, JavaScript or Svelte (script)
- rule: ts-errors
- no_throws: TypeScript has no `throws` clause, so a thrown error or a rejected promise is invisible in the signature: nothing tells a caller the call can fail.
- result: a positional tuple, the error last, typed `readonly [T, null] | readonly [null, E]`
- result_short: a tuple with the error last, or a `Promise` of it
- named: the object form `{ value: T; error: E }`
- raises: throws or rejects
- raising: A `throw`, or a rejected `Promise`,
- unset: `null`
- set: non-`null`
- both: A result with both sides non-null, or both null
- check: narrowing on `error` (`if (error !== null)` or `if (result.error !== null)`)
- api_raises: throws
- raising_apis: `fetch`, `JSON.parse`, a library call
- exception: throw
- raise_noun: `throw`
- where: in a boot path (an executable's entry in `bin/`) and at a framework-required boundary (SvelteKit's `error()` and `redirect()` in `load` and actions)
- forbid_raise: A `throw` outside boot or a framework boundary
- check_raise: A remaining `throw` is boot or a named framework boundary.
- unit: module
- wrap: the domain error carries the original in a `cause` field, like Go's `%w`
- verbs: `load user`, `save order`
- wrapped_with: with a `cause` field
- match: a `switch` over the union's `kind`, or `instanceof` for a class
- closed: a closed set of domain errors: a discriminated union on `kind`, or a small class hierarchy
- thrown: thrown
- error_type: the closed set of domain errors
- status_how: A SvelteKit hook or adapter maps the error's `kind` to a status with a `switch`.
- transport: an HTTP
- join: a domain error variant with a `causes` list, never an `AggregateError`
- field: a typed field of the error

## Applies to

Fact: Dart states the same idea in [[dart-errors]].

## When

- Writing a TypeScript or JavaScript function whose outcome can fail with a domain error.
- Deciding whether to throw, reject, or return an error.
- Consuming a result at a call site.
- Wrapping an API that throws (`fetch`, `JSON.parse`, a library call).
- Writing a framework boundary that itself requires a throw (a SvelteKit `load` or action).

## Clauses

### result-form

Fact: An async function returns a `Promise` of that tuple; it resolves, never rejects.

### named-option

### one-side-set

Fact: The union type makes both-set or both-null a compile error.

### caller-checks

Fact: No analyzer reports an ignored error. Under `strict`, `tsgo` refuses a read of a value that may still be `null`, but it does not see `user!.name`.

Forbidden: A `try`/`catch` at the call site standing in for the error check.

### catch-at-boundary

### no-silent-swallow

### raise-only-boot

Fact: The unreachable arm of an exhaustive `switch` (type `never`) may also throw. Name the boundary in a comment unless it is obvious. `error-flow` reports a thrown error class; tag the line above `// panic: <why>` or `// framework: <contract>` to keep it.

### wrap-with-cause

Fact: A caught exception is kept as `cause`, never dropped.

### wrap-adds-context

Fact: `empty-wrap` reports `new XError('', { cause })` and `new XError({ cause })`: a blank message with the cause as the only content.

### match-by-kind

### closed-error-type

Forbidden: An ad-hoc error type, or a bare `string` or `Error`, in the error position.

### status-at-transport

### join-multiple

### standard-error-only

N/A: `github.com/pkg/errors` is a Go module, so the ban on it has no counterpart here.

### message-shape

### log-once

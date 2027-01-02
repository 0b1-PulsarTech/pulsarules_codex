---
id: dart-errors
target: rules/domain/dart-errors.md
name: Errors - Dart result record
go_counterpart: errors
description: A Dart function that can fail returns a result record carrying the value and the DomainError, positional with the error last, named only past 3 results, never throws to signal it; throwing stays at boot and at a framework-mandated throw. The Dart delivery counterpart to Go's (T, error); the error type stays the sealed DomainError hierarchy from dart-style.
tags:
    - dart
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

# Errors - Dart result record

> A Dart function that can fail returns a result record, the error last, `(T?, DomainError?)`,
> like Go's `(T, error)`; it never throws to signal failure. Throwing stays at boot and at a
> framework-required boundary.

## Words

- lang: Dart
- subject: Dart
- rule: dart-errors
- no_throws: Dart has no `throws` clause, so a thrown error is invisible in the signature and to the compiler: nothing tells a caller the call can fail.
- result: a positional record, the error last, `(T?, DomainError?)`
- result_short: `(T?, DomainError?)` or its `Future`
- named: the named record `({T? value, DomainError? error})`
- raises: `throw`s
- raising: `throw`ing a `DomainError`
- unset: `null`
- set: non-`null`
- both: A result record with both the value and the error non-null, or both null
- check: `if (result.$2 case final error?) { ... }`, or the equivalent `switch` or pattern match
- api_raises: throws
- raising_apis: `jsonDecode`, `int.parse`, `File.readAsString`, a plugin call
- exception: exception
- raise_noun: `throw`
- where: in a boot path (`main()` in `bin/`) and at a framework-required boundary (a `build()` override, a codegen-called `fromJson` factory, an `Isolate` entry point)
- forbid_raise: A `throw` outside boot or a framework boundary
- check_raise: A remaining `throw` is boot or a named framework boundary.
- unit: package
- wrap: the `DomainError` variant carries the original in a `cause` field, like Go's `%w`
- verbs: `load user`, `save order`
- wrapped_with: with a `cause` field
- match: a pattern or `switch` over the sealed hierarchy
- closed: the `sealed` `DomainError` hierarchy from [[dart-style]]
- thrown: thrown
- error_type: the `sealed` `DomainError` hierarchy
- status_how: A route handler maps the `sealed` `DomainError` to a status with a `switch`.
- transport: an HTTP
- join: a `DomainError` variant with a `causes` list
- field: a typed field of the variant

## Applies to

Fact: The error type is unchanged: the `sealed` `DomainError` hierarchy from [[dart-style]] models the closed set of failure variants; this rule governs how it reaches the caller.

## When

- Writing a Dart function whose outcome can fail with a domain error.
- Deciding whether to throw or return a `DomainError`.
- Consuming a result record at a call site.
- Wiring a framework boundary (a `build()` override, a codegen-called factory, an `Isolate` entry
  point) that itself requires a throw.

## Clauses

### result-form

Fact: An async function returns the same record inside a `Future`.

### named-option

### one-side-set

Fact: The error is the last field of a positional record and the `error` field of a named one.

### caller-checks

Fact: No analyzer reports an ignored error. `dart analyze` refuses a read of a nullable value, even after the error check (which does not promote the value), but it does not see `user!.name`.

Forbidden: A `try`/`catch` at the call site standing in for the error check.

### catch-at-boundary

### no-silent-swallow

### raise-only-boot

Fact: The compiler checks a `switch` over a `sealed` hierarchy, so it needs no throwing arm. Name the boundary in a comment unless it is obvious. `error-flow` reports a thrown error class; tag the line above `// panic: <why>` or `// framework: <contract>` to keep it.

### wrap-with-cause

### wrap-adds-context

Fact: `empty-wrap` reports `XError(cause: error)` and `XError('', cause: error)`: a blank message with the cause as the only content.

### match-by-kind

### closed-error-type

Forbidden: An ad-hoc error type in the error position instead of the `sealed DomainError` hierarchy.

### status-at-transport

### join-multiple

### standard-error-only

N/A: `github.com/pkg/errors` is a Go module, so the ban on it has no counterpart here.

### message-shape

### log-once

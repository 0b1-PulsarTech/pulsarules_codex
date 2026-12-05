---
id: dart-errors-named
target: rules/domain/dart-errors-named.md
variant: named
name: Errors - Dart named result record
go_counterpart: errors
description: The named result record, ({T? value, DomainError? error}), for a Dart project whose .pulsarules.yaml sets errors result_form to named; it replaces the positional default of dart-errors.
tags:
    - dart
    - errors
---

# Errors - Dart named result record

> A Dart project that sets `errors: {result_form: named}` returns the named record
> `({T? value, DomainError? error})` from every function that can fail.

## Words

- named_form: the named record `({T? value, DomainError? error})`
- positional: the positional `(T?, DomainError?)`
- async_named: an async function returns it inside a `Future`
- named_check: `if (result.error case final error?) { ... }`, then use `result.value`

## Applies to

Override: Applies to: Dart code on `errors.result_form: named`. These clauses win over [[dart-errors#result-form]] and the `$1`/`$2` access of [[dart-errors#caller-checks]]; the rest of that rule stands. Unset or `positional` keeps the default.
Why: A variant states when it applies and which clauses of the main rule it replaces, not the shared preamble.

## When

- Writing or consuming a Dart result record in a project on `errors.result_form: named`.

## Clauses

### named-result

Fact: A project alias, `typedef Result<T> = ({T? value, DomainError? error});`, is the usual spelling.

### named-check

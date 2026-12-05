---
id: py-errors-named
target: rules/domain/py-errors-named.md
variant: named
name: Errors - Python named result
go_counterpart: errors
description: The frozen dataclass result with value and error fields for a Python project whose .pulsarules.yaml sets errors result_form to named; it replaces the positional tuple default of py-errors.
tags:
    - python
    - errors
---

# Errors - Python named result

> A Python project that sets `errors: {result_form: named}` returns a frozen dataclass with `value`
> and `error` fields from every function that can fail.

## Words

- named_form: a frozen dataclass with `value` and `error` fields
- positional: the positional tuple
- async_named: an `async def` returns it from the coroutine
- named_check: `if result.error is not None:`, then use `result.value`

## Applies to

Override: Applies to: Python code on `errors.result_form: named`. These clauses win over [[py-errors#result-form]]; the rest of that rule stands. Unset or `positional` keeps the default.
Why: A variant states when it applies and which clause of the main rule it replaces, not the shared preamble.

## When

- Writing or consuming a result in a Python project on `errors.result_form: named`.

## Clauses

### named-result

### named-check

---
id: py-errors-named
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

Applies to: Python code in a project installed with `errors.result_form: named`. Precedence: with
this rule installed, its clause wins over the tuple wording of clause 1 in [[py-errors]]; every
other clause of that rule stands. A project that sets nothing, or `positional`, keeps the tuple
default.

{{define "when"}}
- Writing or consuming a result in a Python project on `errors.result_form: named`.
{{end}}

{{define "must"}}
1. Return a frozen dataclass with `value` and `error` fields for every result, whatever its field
   count, never the positional tuple; an `async def` returns it from the coroutine.
2. Check the field by name: `if result.error is not None:` before reading `result.value`.
{{end}}

{{define "examples"}}
Clauses 1 and 2 - the named result, checked by field name.

Bad:

```python
def describe(result: tuple[User, None] | tuple[None, DomainError]) -> str:
    user, error = result
    return error.code if error is not None else user.name
```

Good:

```python
@dataclass(frozen=True)
class Loaded:
    value: User | None
    error: DomainError | None


def describe(result: Loaded) -> str:
    if result.error is not None:
        return result.error.code
    return result.value.name
```
{{end}}

{{define "forbidden"}}
- A positional tuple result in a project on `errors.result_form: named`.
- Reading `result.value` with no preceding check of `result.error`.
{{end}}

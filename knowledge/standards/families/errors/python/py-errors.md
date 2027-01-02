---
id: py-errors
target: rules/domain/py-errors.md
name: Errors - Python result
go_counterpart: errors
description: A Python function that can fail returns a result, a tuple with the error last, a frozen dataclass only past 3 results, and never raises to signal a recoverable failure; an API that raises is caught and converted at its boundary. raise stays at boot and at a framework-mandated boundary. The Python delivery counterpart to Go's (T, error); the error type is a closed set of domain errors.
tags:
    - python
    - errors
analyzers:
    - error-flow
enforced_by:
    "raise-only-boot": [error-flow]
    "no-silent-swallow": [swallowed-error]
    "match-by-kind": [error-text-match]
    "message-shape": [error-message-shape]
---

# Errors - Python result

> A Python function that can fail returns a result, a tuple with the error last, like Go's
> `(T, error)`; it never raises to signal failure. `raise` stays at boot and at a
> framework-required boundary.

## Words

- lang: Python
- subject: Python
- rule: py-errors
- no_throws: Python has no `throws` clause, so a raised exception is invisible in the signature: nothing tells a caller the call can fail.
- result: a positional tuple, the error last, annotated `tuple[T, None] | tuple[None, E]`
- result_short: a tuple with the error last
- named: a frozen dataclass with `value` and `error` fields
- raises: raises
- raising: A `raise`
- unset: `None`
- set: non-`None`
- both: A result with both sides set, or both `None`
- check: `value, error = load(key)` then `if error is not None:`
- api_raises: raises
- raising_apis: `json.loads`, `open`, an HTTP client, a library call
- exception: exception
- raise_noun: `raise`
- where: in a boot path (`__main__.py`) and at a framework-required boundary (an `abc` hook, a request handler)
- forbid_raise: A `raise` outside boot or a framework boundary
- check_raise: A remaining `raise` is boot or a named framework boundary.
- unit: package
- wrap: the domain error carries the original in a `cause` field, like Go's `%w`
- verbs: `load user`, `save order`
- wrapped_with: with a `cause` field
- match: `match` or `isinstance`
- closed: a closed set of domain errors: a union of frozen dataclasses, each a `kind`, never a bare `str` or `Exception`
- thrown: raised
- error_type: the closed set of domain errors
- status_how: A request handler maps the error dataclass to a status with `match`.
- transport: an HTTP
- join: a domain error variant with a `causes` list, never an `ExceptionGroup`
- field: a typed field of the error

## Applies to

Fact: TypeScript states it in [[ts-errors]] and Dart in [[dart-errors]].

## When

- Writing a Python function whose outcome can fail with a domain error.
- Deciding whether to raise or return an error.
- Consuming a result at a call site.
- Wrapping an API that raises (`json.loads`, `open`, an HTTP client, a library call).
- Writing a framework boundary that itself requires a raise (an `abc` hook, a request handler).

## Clauses

### result-form

Fact: An `async def` returns that tuple from the coroutine; it never raises out of the `await`.

### named-option

### one-side-set

Fact: The union annotation makes both-set or both-`None` a type error.

### caller-checks

Fact: No analyzer reports an ignored error in Python.

Forbidden: A `try`/`except` at the call site standing in for the error check.

### catch-at-boundary

Fact: Catch the narrowest exception type, never a bare `except:` or `except Exception: pass`.

Forbidden: A bare `except:`; `except Exception: pass`.

Check: Each wrapper catches the narrowest exception type.

### no-silent-swallow

### raise-only-boot

Fact: The unreachable arm of an exhaustive `match` (`assert_never`) may also raise. Name the boundary in a comment unless it is obvious. `error-flow` reports a raised error class; tag the line above `# panic: <why>` or `# framework: <contract>` to keep it.

### wrap-with-cause

Fact: A converted exception is kept as `cause`, never dropped.

### wrap-adds-context

Fact: `empty-wrap` reports `XError('', cause=err)`, `XError(cause=err)` and a `raise XError() from err` with no message.

### match-by-kind

### closed-error-type

Forbidden: An ad-hoc error type, or a bare `str` or `Exception`, in the error position.

### status-at-transport

### join-multiple

### standard-error-only

N/A: `github.com/pkg/errors` is a Go module, so the ban on it has no counterpart here.

### message-shape

### log-once

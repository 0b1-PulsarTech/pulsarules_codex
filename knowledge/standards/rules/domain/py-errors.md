---
id: py-errors
name: Errors - Python result
go_counterpart: errors
description: A Python function that can fail returns a result, a tuple with the error last, a frozen dataclass only past 3 results, and never raises to signal a recoverable failure; an API that raises is caught and converted at its boundary. raise stays for a broken invariant or a framework-mandated boundary. The Python delivery counterpart to Go's (T, error); the error type is a closed set of domain errors.
tags:
    - python
    - errors
---

# Errors - Python result

> A Python function whose outcome can fail returns a result carrying both the success value and the
> error, a tuple with the error last, like Go's `(T, error)` - never raises to signal that outcome.
> `raise` stays for a broken invariant (a programmer error with no recovery) or a boundary a
> framework requires to raise.

Applies to: any Python function that can fail with a domain error: validation, a not-found lookup,
an operation the caller might retry with different input. Python has no `throws` clause and no
checked exceptions, so a raised exception is invisible in the signature: nothing in the type tells
a caller the call can fail, and nothing forces them to handle it. This is the Python delivery
counterpart to [[errors]]'s `(T, error)` return - the principle (failure is part of the return
type, not a side channel) is the same; only the shape differs. TypeScript states it in
[[ts-errors]] and Dart in [[dart-errors]].

{{define "when"}}
- Writing a Python function whose outcome can fail with a domain error.
- Deciding whether to raise or return an error.
- Consuming a result at a call site.
- Wrapping an API that raises (`json.loads`, `open`, an HTTP client, a library call).
- Writing a framework boundary that itself requires a raise (an `abc` hook, a request handler).
{{end}}

{{define "must"}}
1. A function that can fail returns a positional tuple with the error last, annotated as a union,
   `tuple[T, None] | tuple[None, E]`, and never raises to signal that failure. An `async def`
   returns that tuple from the coroutine; it does not raise out of the `await`. The named form, a
   frozen dataclass with `value` and `error` fields, is allowed only where a tuple would exceed 3
   elements, the point `too-many-results` fires for Go: past it, return one named type so call
   sites read by field name. Positional is the default; a project whose `.pulsarules.yaml` sets
   `errors: {result_form: named}` uses the frozen dataclass for every result instead, and its
   installed skill says so ([[py-errors-named]]).
2. Exactly one side is `None` on return: an `error` of `None` means the value is the result; a
   non-`None` error means the value carries no meaning the caller may read. The union annotation
   makes a function returning both set or both `None` a type error rather than a convention.
3. A caller checks the error before using the value: `value, error = load(key)` followed by
   `if error is not None:` is the checkable form. Using the value without a preceding error check
   is the Python analogue of ignoring a Go `err` return.
4. Catch at the boundary of an API that raises (`json.loads`, `open`, an HTTP client, a library
   call) and convert to the result there, in one small wrapper; the exception never travels past
   that wrapper. Catch the narrowest exception type, never a bare `except:`, and never
   `except Exception: pass`.
5. `raise` stays for a genuinely unrecoverable programmer error (a broken invariant, a state the
   code proves unreachable, `assert_never`) - the Python analogue of Go's `panic` - and at a
   boundary a framework requires to raise. Name the boundary in a comment when it is not obvious
   why a result was not used.
6. The error type is a closed set of domain errors - a union of frozen dataclasses, each a
   `kind`, the Python analogue of Dart's sealed `DomainError` - never a bare `str` or `Exception`.
   This rule changes delivery (returned, not raised), never the type itself. Match an error by its
   type with `match` or `isinstance`, never by comparing or parsing its message text.
7. Wrap a failure that crosses a package boundary: the domain error carries the original in a
   `cause` field and its message leads with a verb (`load user`, `save order`), so the chain reads
   like Go's `%w` wrap. When an exception is converted at a boundary the original is kept as
   `cause`, never dropped.
8. An error message is lowercase with no trailing punctuation, including acronyms, and
   low-cardinality: variable data (ids, paths, user input) goes in a typed field of the error,
   never interpolated into the message text, so logs group by message. Log an error once, where it
   is handled, never log and also return it.
{{end}}

{{define "examples"}}
Clauses 1, 3, 4 and 6 - a closed error type, a result with the error last, the check before the
value, and the raising API wrapped once at its boundary.

Bad:

```python
import json


def parse_price(raw: str) -> int:
    decoded = json.loads(raw)
    if not isinstance(decoded.get("cents"), int):
        raise ValueError("invalid price")
    return decoded["cents"]
```

Good:

```python
import json
from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class InvalidJSON:
    pass


@dataclass(frozen=True, slots=True)
class InvalidShape:
    pass


PriceError = InvalidJSON | InvalidShape
PriceResult = tuple[int, None] | tuple[None, PriceError]


def parse_price(raw: str) -> PriceResult:
    try:
        decoded = json.loads(raw)
    except json.JSONDecodeError:
        return None, InvalidJSON()
    if not isinstance(decoded, dict) or not isinstance(decoded.get("cents"), int):
        return None, InvalidShape()
    return decoded["cents"], None


def doubled(raw: str) -> PriceResult:
    cents, error = parse_price(raw)
    if error is not None:
        return None, error
    return cents * 2, None
```

Clauses 7 and 8 - a wrap that keeps the cause, a typed field in place of interpolated data, a
lowercase message.

Bad:

```python
def wrap_load(inner: Exception, user_id: str) -> Exception:
    return RuntimeError(f"Failed to load user {user_id}.")
```

Good:

```python
from dataclasses import dataclass


@dataclass(frozen=True, slots=True)
class LoadUserFailed:
    user_id: str
    cause: object
    message: str = "load user"


def wrap_load(cause: object, user_id: str) -> LoadUserFailed:
    return LoadUserFailed(user_id=user_id, cause=cause)
```
{{end}}

{{define "forbidden"}}
- `raise`-ing a domain error for a recoverable failure.
- A result with both sides set, or both `None`.
- Using the value from a result with no preceding check of the error.
- A `try`/`except` at the call site standing in for checking the result's error.
- A new ad-hoc error type, or a bare `str` or `Exception`, in the error position instead of the
  closed set of domain errors.
- An exception that escapes an API wrapper instead of being converted to the result there; a bare
  `except:`; `except Exception: pass`.
- Comparing or parsing an error's message text; a wrap that drops the original as `cause`.
- A message with a capital, trailing punctuation or interpolated ids, paths or input.
{{end}}

{{define "validation"}}
- [ ] A function that can fail returns a tuple with the error last, a dataclass only past 3 results,
  and never raises to signal that failure.
- [ ] Exactly one of the value and the error is `None` on any return, enforced by the annotation.
- [ ] Every call site checks the error before using the value.
- [ ] Every API that raises is wrapped once, at its boundary, into the result, with the narrowest
  exception type.
- [ ] A remaining `raise` is a broken invariant or a framework-mandated boundary, named as such.
- [ ] The error's type is the closed set of domain errors, matched by type, not by message.
- [ ] A wrapped failure keeps the original as `cause`; messages are lowercase, unpunctuated and carry
  variable data in typed fields.
{{end}}

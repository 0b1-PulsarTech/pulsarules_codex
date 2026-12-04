---
id: py-style
name: Python style
go_counterpart: effective-go
description: Python naming with Go's acronym casing and no stutter, three-group imports, no Any, closed unions with exhaustive match, typed boundary values, no flag, output or mutable-default arguments, whole-value comparison, and no mutable module-level state. The Python analogue of go-style.
tags:
    - python
    - style
---

# Python style

> Python naming with acronyms in capitals and no stutter, three-group imports, no `Any` (`object`
> plus one narrowing at the boundary), closed unions with exhaustive `match`, typed boundary values,
> no flag, output or mutable-default arguments, whole-value comparison, and no mutable module-level
> state.

Applies to: every `.py` file in a Python project. The Python analogue of [[effective-go]],
[[naming]], [[imports]], [[types]], [[flag-arguments]], [[safety]] and [[named-returns]]. Where a Go
clause has no Python reading the clause says why: Go's receivers, `defer`, typed-nil and build-tag
clauses are not restated because Python has none of those constructs. Unlike TypeScript, Python
reaches an imported name through its module (`invoice.Invoice`), so Go's no-stutter clause applies
in full.

{{define "when"}}
- Writing or editing any `.py` file.
- Naming a package, module, class, function or variable.
- Writing or reviewing an import block.
- Choosing between `Any` and `object` at a JSON or HTTP boundary.
- Modeling a closed set of variants (a domain-error union, a result type, a state).
- Adding a module-level list, dict, set or `global` statement.
{{end}}

{{define "must"}}
1. Format with the project formatter (`ruff format`) before finishing; never hand-format (see
   [[formatter-drift]]). Every function and method is fully annotated and the type checker runs in
   strict mode.
2. Never write `Any`. A value whose type is not known until runtime is `object`; the code that
   receives it narrows it once, at the boundary where it enters typed code (`isinstance`, a
   `match` pattern, a schema parse), and every line past that boundary is fully typed.
3. Group imports into three blocks separated by one blank line, each sorted: the standard library,
   third-party packages, then this project's own packages. Use absolute imports; write no unused
   import and no `from module import *` in production code (the star import is Python's dot
   import); never alias the standard library.
4. `snake_case` for modules, packages, functions and variables, `PascalCase` for classes,
   `UPPER_CASE` for constants. Spell an acronym in capitals inside a class name (`HTTPClient`,
   `JWTClaims`) and keep it lowercase in a `snake_case` name (`user_id`, `parse_url`), never
   `HttpClient`, `userId`.
5. Do not stutter: the module name already qualifies its contents, so write `invoice.Invoice`, not
   `invoice.InvoiceService`, and `apperr.new`, not `apperr.new_error`. A function or class repeats
   neither its module name nor its package name.
6. No identifier is a single letter: variables, loop variables, parameters, fields, lambda
   parameters and aliases. A short abbreviation (`srv`, `row`, `idx`) is fine; only `_` is exempt.
7. A property carries no `get_` prefix (`name`, not `get_name()`); reserve `is_`, `has_`, `can_` for
   boolean predicates, and name every boolean variable or field as that question (`is_active`,
   `has_children`, `can_retry`).
8. No `util`, `common` or `helpers` module or package; name a collaborator port for its role
   (`Repository`, `Store`, `Resolver`, `Sender`), never a generic `Port`.
9. A name the framework or the interpreter dictates is exempt from the `snake_case` module rule and
   is never "corrected": `__init__.py`, `__main__.py`, `conftest.py`, and dunder methods.
10. Cross a boundary with a frozen `dataclass`, a `NamedTuple` or a `TypedDict`, never a bare `dict`
    handed to another module; a `dict` stays at the raw JSON edge and is translated once. Wrap a
    domain scalar (an identifier, a code, an email) in a `NewType` instead of passing a bare `str`
    or `int`; money is a minor-unit `int`.
11. Declare a `Protocol` in the consumer module with the smallest method set the consumer needs;
    accept protocols and return concrete values; keep a protocol small.
12. Model a closed set of variants as a union of frozen dataclasses or a `Literal` union, never an
    FSM object. Every `match` over the union is exhaustive and ends in `case _: assert_never(value)`
    so a variant added later is a type error.
13. Model an optional value with its zero value (`0`, `""`, `False`, `()`) and use `T | None` only
    where "never set" must differ from the default and that changes behaviour. A list field of a
    JSON-bound class defaults to an empty list through `field(default_factory=list)`, never `None`.
14. A `bool` parameter that selects one of two behaviours becomes a keyword-only `Enum` or `Literal`
    parameter, or two named functions; a function never fills a list or object passed in just to
    hand a result back, it returns the new value. Past three parameters take a keyword-only
    parameter object, and never index `*args` positionally (`args[0]`).
15. Never use a mutable default argument (`def load(ids=[])`): the default is built once and shared
    by every call, the Python form of the aliasing hazard [[safety]] guards against. Use `None`
    with an explicit rebuild, or a tuple.
16. A function returns at most three results; past that return a frozen dataclass or `NamedTuple`
    so call sites read by field name. When two results share a type, return a `NamedTuple` so the
    names, not the order, tell them apart.
17. Compare a value type whole: a frozen `dataclass` defines `==` once, and the code writes
    `got == want`, never a chain of field comparisons joined by `and` or `or`. Hand out an internal
    list as a `tuple` or a copy, never the live list. Bounds-check an integer before it is packed
    into a fixed width (`struct.pack`, `ctypes`, a numpy dtype), since Python's own integers never
    overflow but the target does.
18. Use the newest fitting language feature and standard-library helper over a hand-rolled one:
    `match`, `dataclass(slots=True)`, `|` unions, `itertools`, `functools`, `pathlib`. No regular
    expression for simple string work: use `startswith`, `endswith`, `in`, `split`, `strip`.
19. No mutable module-level state. A module-level name is bound to an immutable value (a number, a
    string, a tuple, a frozen dataclass), a function or a class, and is marked `Final`. A
    module-level `list`, `dict`, `set` or instance that is later written, and every `global`
    statement, is a hidden global that every importer shares and no test isolates. State lives in
    an object built by a constructor or factory, or in a parameter. The exempt set is a closed
    list: `__all__`, `TypeVar` and `NewType` declarations, type aliases and sentinel error values.
20. Await every coroutine; keep every `asyncio.create_task` result and await it, or run the work in
    an `asyncio.TaskGroup` that owns it. A task whose reference is dropped can be collected midway
    and its failure is never seen.
21. Early returns over deep nesting; keep functions under about 50 lines and complexity under
    about 10; one concept per file, about 180 lines. Delete dead code; a `# type: ignore` carries
    its error code and a reason.
22. No `print` in non-test code; log through the injected logger (see [[logging]]). No bare
    `except:` and no `except Exception: pass`.
{{end}}

{{define "examples"}}
Clauses 4, 5 and 12 - acronym casing, no stutter, and an exhaustive match.

Bad:

```python
from __future__ import annotations
import requests, os
from .models import *

class HttpClient:
    def get_url(self, i: int) -> str:
        return ""

class InvoiceService:
    pass

def area(shape):
    match shape:
        case Circle():
            return 1
        case _:
            return 0
```

Good:

```python
import os
from typing import assert_never

from acme.models import Circle, Square


class HTTPClient:
    def url(self, index: int) -> str:
        return os.environ.get("BASE_URL", "") + str(index)


class Invoice:
    pass


def area(shape: Circle | Square) -> int:
    match shape:
        case Circle(radius=radius):
            return radius * radius
        case Square(side=side):
            return side * side
        case _:
            assert_never(shape)
```

Clauses 14, 15 and 17 - a keyword-only enum instead of a flag, no mutable default, one whole-value
comparison.

Bad:

```python
def send(message: Message, urgent: bool) -> None: ...

def load(ids: list[str] = []) -> list[Thing]:
    ids.append("x")
    return []

def same(left: Event, right: Event) -> bool:
    return left.id == right.id and left.kind == right.kind
```

Good:

```python
from dataclasses import dataclass
from enum import Enum


class Priority(Enum):
    NORMAL = "normal"
    URGENT = "urgent"


def send(message: Message, *, priority: Priority) -> None: ...


def load(ids: tuple[str, ...] = ()) -> list[Thing]:
    return [Thing(id=item) for item in ids]


@dataclass(frozen=True, slots=True)
class Event:
    id: str
    kind: str
    at: int


def same(left: Event, right: Event) -> bool:
    return left == right
```

Clause 19 - no mutable module-level state.

Bad:

```python
request_count = 0
cache: dict[str, Thing] = {}

def track() -> int:
    global request_count
    request_count += 1
    return request_count
```

Good:

```python
from typing import Final

RETRY_LIMIT: Final = 3


class Tracker:
    def __init__(self) -> None:
        self._count = 0

    def track(self) -> int:
        self._count += 1
        return self._count


def new_cache() -> dict[str, Thing]:
    return {}
```
{{end}}

{{define "forbidden"}}
- `Any` in application code, an unannotated function, a type checker that is not strict.
- An import block that mixes standard-library, third-party and local origins in one paragraph; a
  star import in production code; an alias of a standard-library module.
- `HttpClient`, `userId` acronym casing; a stuttering name (`invoice.InvoiceService`); a
  single-letter identifier; a `get_`-prefixed getter; a boolean named as a bare noun; a `util`,
  `common` or `helpers` module.
- A bare `dict` crossing a module boundary; a bare `str` or `int` for a domain scalar.
- An FSM object for a closed variant set; a `case _` that returns a default on a closed union.
- A boolean flag parameter; an output argument; a mutable default argument; a positional index
  into `*args`; a function returning four or more results; a chain of field comparisons; a live
  internal list handed out.
- A module-level mutable collection or instance written after creation; a `global` statement.
- A coroutine never awaited; a dropped `create_task` result; a `print` in non-test code; a bare
  `except:`.
{{end}}

{{define "validation"}}
- [ ] `ruff format` prints no change; every function is annotated; the type checker is strict.
- [ ] No `Any`; every runtime-typed value is `object` narrowed once at its boundary.
- [ ] Imports are three blank-line-separated groups, absolute, with no star import.
- [ ] Names follow the casing rules, acronyms in capitals in class names, no stutter, no
  single-letter identifier, no `get_` prefix, booleans as questions, no `util`/`common`/`helpers`.
- [ ] A boundary carries a frozen dataclass, `NamedTuple` or `TypedDict`; a domain scalar is a
  `NewType`; a protocol is declared by its consumer.
- [ ] A closed variant set is a union with an exhaustive `match` ending in `assert_never`.
- [ ] No flag parameter, output argument, mutable default or `*args` index; at most three results;
  value types compared whole.
- [ ] No mutable module-level state and no `global`; module names are `Final` or immutable.
- [ ] Every coroutine is awaited and every task is held or owned by a `TaskGroup`.
{{end}}

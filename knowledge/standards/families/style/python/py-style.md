---
id: py-style
target: rules/style/py-style.md
name: Python style
go_counterpart: effective-go
description: Python naming with Go's acronym casing and no stutter, three-group imports, no Any, closed unions with exhaustive match, typed boundary values, no flag, output or mutable-default arguments, whole-value comparison, and no mutable module-level state. The Python analogue of go-style.
tags:
    - python
    - style
analyzers:
    - map-order-leak
    - unclosed-resource
judgment: [command-error-only]
enforced_by:
    "acronyms": [naming]
    "await-owned": [context-discipline]
    "close-what-you-open": [unclosed-resource]
    "deterministic-output": [map-order-leak]
    "early-return": [control-flow, complexity]
    "few-results": [too-many-results]
    "field-groups": [field-shape]
    "file-size": [file-size]
    "format": [formatter-drift]
    "named-structs": [loose-dict]
    "no-flag-param": [flag-parameter]
    "no-print": [stray-output]
    "no-shadow-naked": [shadowing]
    "no-single-letter": [single-letter-name]
    "no-top-level-state": [package-level-var]
    "no-variadic-index": [variadic-index]
    "port-names": [naming]
    "same-type-results": [named-returns]
    "small-arity": [complexity]
    "three-blocks": [import-groups]
    "whole-compare": [field-chain-compare]
---

# Python style

> Python naming with acronyms in capitals and no stutter, three-group imports, no `Any` (`object`
> plus one narrowing at the boundary), closed unions with exhaustive `match`, typed boundary values,
> no flag, output or mutable-default arguments, whole-value comparison, and no mutable module-level
> state.

## Words

- scope: every `.py` file in a Python project
- formatter: the project formatter (`ruff format`)
- dead: no unused name; a `# type: ignore` carries its error code and a reason
- newest_scope: language feature or standard-library helper
- newest: `match`, `dataclass(slots=True)`, `|` unions, `itertools`, `functools`, `pathlib`
- untyped: `Any`
- opaque: `object`
- narrow: `isinstance`, a `match` pattern, a schema parse
- regexp: regular expressions
- stringops: `startswith`, `endswith`, `in`, `split`, `strip`
- zeroes: `0`, `""`, `False`, `()`
- nullable: `T | None`
- empty_list: an empty list through `field(default_factory=list)`
- nil_list: `None`
- result_struct: a frozen dataclass or `NamedTuple`
- top_ok: an immutable value (a number, a string, a tuple, a frozen dataclass), a function or a class, marked `Final`
- top_bad: A module-level `list`, `dict`, `set` or instance that is later written, and every `global` statement,
- state_in: an object built by a constructor or factory, or a parameter
- exempt: `__all__`, `TypeVar` and `NewType` declarations, type aliases and sentinel error values
- top_forbid: A module-level mutable collection or instance written after creation; a `global` statement
- print: `print`
- awaitable: coroutine
- detach: `asyncio.create_task`
- casing: `snake_case` for modules, packages, functions and variables, `PascalCase` for classes and `UPPER_CASE` for constants
- unit: module or package
- unit_rule: for its role
- acronyms: `ID`, `HTTP`, `URL`, `JWT`, `RPC`, `API` inside a class name (`HTTPClient`) and lowercase in a `snake_case` name (`user_id`, `parse_url`)
- bad_acronyms: `HttpClient`, `userId`
- stutter_good: `invoice.Invoice`
- stutter_bad: `invoice.InvoiceService`
- file_name: `snake_case.py`
- test_file: `foo_test.py`
- source_file: `foo.py`
- single_scope: variables, loop variables, parameters, fields, lambda parameters and aliases
- exempt_names: `_`
- exempt_verb: is
- get: `get_`
- getter: `name`, not `get_name()`
- predicates: `is_`, `has_` and `can_`
- bool_names: `is_active`, `has_children`, `can_retry`
- bad_bool: `admin: bool` instead of `is_admin`
- unit_field: `average_ticket_minor`
- import_blocks: the standard library, third-party packages, then this project's own packages (absolute imports)
- stdlib_unit: the standard library
- stdlib_unit_cap: The standard library is
- wildcard: `from module import *`
- naming_rule: py-style
- typed: a frozen `dataclass`, a `NamedTuple` or a `TypedDict`
- raw_map: a bare `dict`
- shape: dataclass
- reuse: nest or reuse it
- members: method
- interfaces: protocols
- values: values
- variants: a union of frozen dataclasses or a `Literal` union
- not_variants: an FSM object
- variants_check: a union with an exhaustive `match` ending in `assert_never`
- inherit: `class Child(Parent)`
- immutable: a `@dataclass(frozen=True)`
- cmd_result: the error alone ([[py-errors#result-form]])
- named: a `NewType`
- bare: `str` or `int`
- money: a minor-unit `int`
- whole: a frozen `dataclass` that defines `==` once, written `got == want`
- chain_ops: `and` or `or`
- bool: `bool`
- enum_param: a keyword-only `Enum` or `Literal` parameter
- out_param: a list or object passed in
- param_object: a keyword-only parameter object
- variadic: `*args`
- variadic_ex: `args[0]`
- options: a keyword-only options object
- named_ex: a `NamedTuple` result such as `Bounds(low, high)`
- collection: list
- view: a `tuple`
- alias_forbid: A live internal list handed out; a mutable default argument
- alias_check: Internal lists are handed out as a `tuple` or a copy, and no default argument is mutable.
- unordered: a `set` or `frozenset` (a `set` of strings varies per process under hash randomization; a `dict` keeps insertion order)
- order_fix: pass the collection through `sorted(...)` before it leaves
- leak: A `set` or `frozenset` turned into a list, a hash input or a written file unsorted

## Applies to

Fact: The Python analogue of [[effective-go]], [[naming]], [[imports]], [[types]], [[flag-arguments]], [[safety]] and [[named-returns]].
Go's receivers, `defer`, typed-nil and build-tag clauses are not restated: Python has none of those constructs.

## When

- Writing or editing any `.py` file.
- Naming a package, module, class, function or variable; writing an import block.
- Choosing `object` over `Any`, or modeling a closed set of variants.

## Clauses

### format

### early-return

### file-size

### dead-code

### comment-checks

N/A: `doc-comment` and `body-header-comment` are Go analyzers; [[comments]] states the comment policy for every language.

### newest-feature

### receivers

N/A: A method binds `self` explicitly, so Python has no value-or-pointer receiver choice.

### any-spelling

N/A: Python has no `interface{}` spelling; the `Any` ban is [[py-style#no-untyped]].

### no-untyped

Fact: Every function and method is fully annotated and the type checker runs in strict mode.
Forbidden: `Any` in application code, an unannotated function, a type checker that is not strict.

### compile-assert

N/A: The type checker verifies a `Protocol` structurally at each use, so no assertion line exists.

### no-shadow-naked

### infer-generics

N/A: A generic function infers its type variable from the argument (`first(items)`), so a call site spells none.

### no-simple-regexp

### optional-zero

### json-empty-list

### promoted-field

N/A: Python has no embedded struct; a `dataclass` constructor call names every field.

### few-results

### grouped-interfaces

N/A: Python has no `type ( ... )` block; each `Protocol` is a module-level class.

### no-top-level-state

### no-print

Fact: No bare `except:` and no `except Exception: pass`.
Forbidden: A bare `except:`.

### await-owned

Override: Await every coroutine; keep every `asyncio.create_task` result and await it, or run it in an `asyncio.TaskGroup`.
Why: An asyncio task is owned by holding its reference, not by a marker call.
Forbidden: A dropped `create_task` result.

### deterministic-output

### casing

### package-names

### acronyms

### no-stutter

Fact: Likewise `apperr.new`, not `apperr.new_error`.

### file-names

Fact: A file name the framework or the interpreter dictates is exempt and never "corrected": `__init__.py`, `__main__.py`, `conftest.py`, and dunder methods.

### colocated-tests

N/A: Test placement (`foo_test.py` beside `foo.py`) is stated by [[py-testing]], not here.

### no-single-letter

### port-names

### no-get-prefix

### bool-questions

### unique-type-names

N/A: `type-name-collision` is a Go analyzer and does not read `.py` files.

### unit-in-name

### three-blocks

### proto-alias

N/A: Python imports a generated stub by its own module name (`foo_pb2`), so no alias scheme applies.

### import-hygiene

### named-structs

### consumer-ports

Fact: The interface is a `Protocol`.

### ireturn

N/A: `ireturn` is a Go linter; a Python `Protocol` has no interface-versus-concrete return to flag.

### closed-variants

Fact: Every `match` is exhaustive and ends in `case _: assert_never(value)`, so a new variant is a type error.
Forbidden: A `case _` that returns a default on a closed union.

### composition

### domain-scalars

### field-groups

### generic-params

N/A: A `Protocol` can declare a generic method, so the Go placement order for type parameters does not carry over.

### generic-methods

N/A: A `Protocol` can declare a generic method, so no port-model bar applies.

### whole-compare

### immutable-values

### no-flag-param

### no-output-arg

### small-arity

Fact: A keyword-only parameter (after `*`) and `**kwargs` do not count; `*args` counts once.

### no-variadic-index

### command-error-only

### defer-results

N/A: Python has no named results and no `defer`; cleanup that must see the outcome goes in `try`/`finally` or a `with` block.

### same-type-results

### api-result-names

N/A: Python has no named results; a boundary result is named by its `NamedTuple` field, as in `Claims(claims, error)`.

### redeclare

N/A: Python has no `:=` that re-binds a result; the walrus operator `:=` always binds a new name.

### naked-return

N/A: Python has no named results, so every `return` carries its value.

### accumulator

N/A: Python has no named results to misuse as a working `result` variable.

### typed-nil

N/A: Python has no typed nil: `None` carries no static pointer type.

### loop-defer

N/A: Python has no `defer`; a `with` block in a loop body releases once per iteration.

### close-what-you-open

Fact: Open inside a `with` block.

### no-live-view

Fact: Never use a mutable default argument (`def load(ids=[])`): it is built once and shared by every call; use `None` or a tuple.

### retained-substring

N/A: Python exposes no backing-array control over a `str`, so slicing has no `strings.Clone` counterpart.

### narrowing

Fact: Python integers never overflow but a fixed-width target does: `struct.pack`, `ctypes`, a numpy dtype.

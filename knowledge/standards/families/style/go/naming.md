---
id: naming
target: rules/style/naming.md
group: naming
name: Naming
description: MixedCaps identifiers, lowercase single-word packages, correct acronym casing, no stuttering.
tags:
    - go
    - style
linters:
    - stylecheck
    - revive
analyzers:
    - naming
    - single-letter-name
    - forbidden-token
    - type-name-collision
    - missing-test-mirror
enforced_by:
    "colocated-tests": [missing-test-mirror]
    "no-single-letter": [single-letter-name]
    "unique-type-names": [type-name-collision]
---

# Naming

> MixedCaps identifiers, lowercase single-word packages, correct acronym casing, no stuttering.

## Words

- scope: all Go identifiers, packages, files, and tests
- casing: MixedCaps for exported names and mixedCaps for unexported ones, never `snake_case`
- unit: package
- unit_rule: lowercase, single-word, with no underscore
- acronyms: `ID`, `HTTP`, `URL`, `JWT`, `RPC`, `API` (never `Id`, `Http`, `Url`, `Jwt`)
- bad_acronyms: `Id`/`Http`/`Url`/`Jwt`
- stutter_good: `invoice.Invoice`
- stutter_bad: `invoice.InvoiceService`
- file_name: `snake_case.go`; group action verbs (`create_thing.go`, `list_things.go`)
- test_file: `<source>_test.go`
- source_file: `<source>.go`
- single_scope: variables, loop variables (even a pure index), parameters, results, receivers, struct fields, interface methods, functions, types, type parameters (receiver type parameters included), constants, labels, import aliases and the package name
- exempt_names: `_` and a `testing` T/B/F/M/TB parameter
- exempt_verb: are
- get: `Get`
- getter: `Name()`, not `GetName()`
- predicates: the `Is`/`Has`/`Can` prefixes (`IsValid()`, `HasChildren()`, `CanRetry()`)
- bool_names: prefixed `is`/`has`/`can` (`isActive`, `hasChildren`, `canRetry`)
- bad_bool: `admin bool` instead of `isAdmin`, `active bool` instead of `isActive`
- unit_field: `AverageTicketMinor`

## Applies to

## When

- Naming a package, type, function, constant, file, or test.
- Reviewing names for clarity and consistency.

## Clauses

### casing

Forbidden: `snake_case` identifiers.

### package-names

### acronyms

### no-stutter

Fact: Likewise `apperr.New`, not `apperr.NewError`.

### file-names

### colocated-tests

Fact: `missing-test-mirror` checks it once `extensions` lists `.go`.
Check: Files are `snake_case.go`; tests colocated as `<source>_test.go`.

### no-single-letter

Fact: `single-letter-name` reports it.
Check: No single-letter identifier of any kind; only `_` and a testing T/B/F/M/TB parameter.

### port-names

Fact: Also `Notifier`; never a transport-leaking name like `metaAPIPort`, even when the implementation is an HTTP-API client.
Forbidden: A generic `Port`/`metaAPIPort` collaborator-port name; name the port for its role.

### no-get-prefix

Check: Getters carry no `Get` prefix; boolean predicates use `Is`/`Has`/`Can`.

### bool-questions

Check: Boolean variables and fields read as an `is`/`has`/`can` true/false question.
Fact: This generalises the anti-`isAdmin` special case in [[authorization]] (which forbids a permission boolean outright) to every boolean identifier: even where a boolean is the right type, its name must ask the question it answers.

### unique-type-names

### unit-in-name

---
id: go-strict
name: Go strict profile
description: The stricter Go clauses of the strict profile - never else, never regexp, role files (ports.go, errors.go, models.go), interface assertions first, panic only in main, explicit DI binding, no generic names - plus the objective clauses of the owner's Go patterns.
tags:
    - go
    - style
    - strict
analyzers:
    - forbidden-import
    - file-role
    - assertion-position
enforced_by:
    "no-regexp-import": [forbidden-import]
    "role-files": [file-role]
    "assertion-group-first": [assertion-position]
target: rules/style/go-strict.md
---

# Go strict profile

> The stricter Go clauses of the strict profile. They sit on top of [[effective-go]], [[naming]],
> [[types]] and [[errors]]; none of them applies on the recommended profile.

## When

- Writing or editing any `.go` file in a project on the strict profile.
- Creating a package, naming a directory, or splitting a package into files.
- Declaring an interface, a sentinel error, a request or response struct, or an interface assertion.
- Reaching for `else`, `regexp`, `panic` or a `util`-style name.

## Clauses

### no-else

### no-regexp-import

### role-files

### port-in-consumer

### assertion-group-first

### panic-only-in-main

### bind-interfaces-explicitly

### constructor-returns-struct

### functional-options-optional-only

### variants-via-registry

### coded-domain-error

### single-use-constant

### no-generic-names

### no-tool-names

### magic-number-warning

### mockgen-directive-placement

---
id: usecase-layout
name: Use-case layout
description: A UseCase struct with a consumer-declared Repository port and the per-request principal; one action per file with a typed Input; infra errors translated to the domain-error type; a factory constructor.
tags:
    - go
    - domain
dependencies:
    - transport
    - authorization
    - dependency-injection
composes:
    - user-from-context
target: patterns/domain/usecase-layout.md
---

# Use-case layout

> A `UseCase` struct holding its consumer-declared `Repository` port and the per-request principal;
> one action per file with a typed `Input` and an entity+error return; infra errors translated to
> the domain-error type; `mockgen` mocks; a factory constructor.

## Applies to

## When

- Creating a feature use-case package.
- Adding an action (method) to a use case.
- Declaring the `Repository` (or other ports) the use case depends on.

## Clauses

### no-global-state

### pure-use-case

### consumer-ports

### handlers-through-use-case

### domain-types-only

### facade-between-use-cases

### typed-input-per-action

### decisions-in-use-case

### factory-and-mock

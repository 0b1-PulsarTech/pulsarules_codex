---
id: interop
name: Cross-module interop via facades
description: Any call crossing a feature/module boundary goes through a consumer-declared facade port; the provider is unaware of the consumer.
tags:
    - go
    - interop
dependencies:
    - transport
    - dependency-injection
linters:
    - depguard
target: rules/architecture/interop.md
---

# Cross-module interop via facades

> Any call crossing a feature/module boundary goes through a consumer-declared facade port,
> implemented in an `interop/facades/` package; the provider is unaware of the consumer; the
> injector resolves the port structurally.

## When

- One feature/module needs to call another's use case.
- Designing the seam between two bounded contexts.
- Mocking a cross-feature dependency for tests.

## Clauses

### calls-through-facade

### facade-struct-placement

### facade-registered-singleton

### mock-the-port

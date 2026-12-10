---
id: user-from-context
name: Principal (user) from context
description: The per-request principal is resolved from JWT claims by a factory registered in the injector; the use case declares it as a constructor argument; the domain never imports JWT types.
tags:
    - go
    - bootstrap
    - auth
dependencies:
    - dependency-injection
    - authorization
target: patterns/domain/user-from-context.md
---

# Principal (user) from context

> The per-request principal is resolved from JWT claims by a factory registered in the injector; the
> use case declares it as a constructor argument; no manual threading of the user through every
> call; the domain never imports JWT types.

## Applies to

## When

- Wiring the per-request principal (operator/user) into use cases.
- Loading identity/permissions from a JWT without re-parsing it in the domain.

## Clauses

### principal-factory

### constructor-arg

### jwt-confined

### per-request-permissions

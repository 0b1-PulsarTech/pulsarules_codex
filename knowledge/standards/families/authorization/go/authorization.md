---
id: authorization
name: Authorization
description: Bitwise, reflection-free, per-module permission schemas; checks at the call site via the access gate (never ad-hoc isAdmin); a registry built at boot and injected; one marshal format for DB column and JWT claim.
tags:
    - go
    - security
    - authorization
dependencies:
    - errors
    - dependency-injection
target: rules/domain/authorization.md
---

# Authorization

> Bitwise, reflection-free, per-module permission schemas; checks at the call site via the `access`
> gate (never an ad-hoc `isAdmin`); a registry built at boot and injected; one marshal format for
> the DB column and the JWT claim.

## When

- Protecting an endpoint or use case with a permission.
- A module declaring its own permission schema.
- Granting/revoking permissions to an operator.
- Marshalling permissions for the DB column or the JWT claim.
- Wiring the permission registry at bootstrap.

## Clauses

### module-marker-type

### append-only-schema

### mint-typed-handles

### enforce-at-call-site

### grant-by-assigning

### registry-built-at-boot

### one-marshal-format

### gate-is-authoritative

### cap-module-permissions

### session-access-only-narrows

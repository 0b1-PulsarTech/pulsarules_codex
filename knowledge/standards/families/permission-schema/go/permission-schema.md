---
id: permission-schema
name: Per-module permission schema
description: A zero-size phantom marker with a stable ID; an append-only DefineModule schema; typed Permission handles; checks at the call site via the access gate; a registry built at boot and injected; one marshal format for DB column and JWT claim.
tags:
    - go
    - security
    - authorization
dependencies:
    - authorization
    - dependency-injection
target: patterns/domain/permission-schema.md
---

# Per-module permission schema

> A zero-size phantom marker type with a stable `ID()`; an append-only `DefineModule` schema; typed
> `Permission[M]` handles minted via the schema's `Perm`, injected or declared as package-level enum
> handles; checks at the call site via the `access` gate; a registry built at boot and injected; one
> marshal format for the DB column and the JWT claim. Reflection-free; caps a module at 64
> permissions.

Reference tools: a bitwise, reflection-free permission engine; Go 1.26 recursive
generic types.

## Clauses

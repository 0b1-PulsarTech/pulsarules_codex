---
id: sqlc-queries
name: sqlc query authoring
description: .sql query files with one query per -- name header, parameterized; binary(16) IDs overridden; regenerate typed query code; never edit by hand.
tags:
    - go
    - database
dependencies:
    - database
target: patterns/infra/sqlc-queries.md
---

# sqlc query authoring

> Write `.sql` query files with one query per `-- name: QueryName :kind` header, parameterized with
> `?`; binary(16) IDs overridden to a hex-ID type; regenerate the typed query code; never edit it by
> hand.

## Applies to

## When

- Writing or editing a `.sql` query.
- Regenerating typed query code.

## Clauses

### query-headers-parameterized

### hex-id-override

### regenerate-never-edit

### no-tenant-predicate

### no-cross-feature-joins

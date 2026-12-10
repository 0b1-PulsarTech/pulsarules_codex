---
id: database
name: Database
description: ent schema -> Atlas migrations -> sqlc typed queries -> repositories that convert rows to domain DTOs via goverter; no raw SQL in handlers; no tenant_id predicate when isolation is connection-level.
references:
    - ent
    - atlas
    - sqlc
    - goverter
tags:
    - go
    - database
dependencies:
    - errors
    - code-placement
linters:
    - gosec
    - depguard
    - sqlc
analyzers:
    - golangci-lint
    - migration-dml
    - sql-order-tiebreak
    - sql-lock-order
    - table-per-file
enforced_by:
    "migrations-hold-schema-only": [migration-dml]
    "unique-order-by-tiebreak": [sql-order-tiebreak]
    "lock-order": [sql-lock-order]
    "one-table-per-file": [table-per-file]
target: rules/infra/database.md
---

# Database

> Schema-as-code (`ent`) -> Atlas migrations -> `sqlc` typed queries -> repositories that convert
> rows to domain DTOs via `goverter` (no generated row types escape) -> errors mapped by a DB error
> wrapper. No raw SQL in handlers/use cases; no `tenant_id` predicate when isolation is
> connection-level.

## When

- Adding or modifying a database entity (table).
- Writing a `.sql` query or generating migrations.
- Creating or editing a repository.
- Mapping generated rows to domain entities.

## Clauses

### author-ent-entities

### atlas-migrations

### one-query-per-header

### regenerate-never-edit

### repository-holds-queries

### goverter-converter

### repository-returns-dtos

### tenant-db-resolver

### real-db-tests

### batch-list-queries

### null-stops-at-repository

### migrations-hold-schema-only

### unique-order-by-tiebreak

### lock-order

### boundary-decoder

### one-table-per-file

---
id: repository-layout
name: Repository layout
description: sqlc + a repo struct holding an unexported *Queries + a goverter converter; per-dialect packages register both concrete and interface bindings; rows converted to domain DTOs; errors wrapped by a DB error mapper.
tags:
    - go
    - database
dependencies:
    - database
composes:
    - sqlc-queries
    - goverter-mapping
target: patterns/infra/repository-layout.md
---

# Repository layout

> sqlc + a repo struct holding an unexported `*Queries` + a goverter converter; per-dialect packages
> register both the concrete and the interface binding the use case consumes; rows converted to
> domain DTOs before returning; errors wrapped by a DB error mapper.

## Applies to

## When

- Creating or editing a repository.
- Mapping generated rows to domain entities.
- Wiring a per-dialect repo package.

## Clauses

### unexported-queries-and-converter

### convert-rows-to-domain

### dbgen-confined

### wrap-sql-errors

### di-registers-both-bindings

### no-string-built-sql

### generated-code-not-hand-edited

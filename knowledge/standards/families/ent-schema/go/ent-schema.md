---
id: ent-schema
name: ent schema authoring
description: Add/edit entities as ent.Schema with Fields/Edges/Indexes/Mixin; no tenant_id when isolation is connection-level; ent is authoring-only.
tags:
    - go
    - database
dependencies:
    - database
target: patterns/infra/ent-schema.md
---

# ent schema authoring

> Add/edit entities as `type X struct{ ent.Schema }` with `Fields()`, `Edges()`, `Indexes()`, and
> `Mixin()` (UUID, Timestamp, SoftDelete). No `tenant_id` field when isolation is
> connection-level. ent is authoring-only; never import the ent client at runtime.

## Applies to

## When

- Adding or changing a database entity (table).
- Generating a migration from a schema change.

## Clauses

### use-mixins

### no-tenant-id

### authoring-only

### atlas-migrations

### schema-location

---
family: ent-schema
languages: [go]
---

# ent schema authoring family

## Applies to

Reference tools: `entgo.io/ent`, Atlas (migration generation).

## Clauses

### use-mixins

Build an entity on the mixins package (UUID/Timestamp/SoftDelete).

### no-tenant-id

Leave `tenant_id` off new tables (field or mixin) when isolation is connection-level.

### authoring-only

Keep ent authoring-only: never import the ent client at runtime, and add no ent runtime hooks or privacy policies.

### atlas-migrations

Generate migrations through the Atlas tasks and refresh `atlas.sum`, never hand-editing a deployed migration or `atlas.sum`.

### schema-location

Keep schema files out of `build/`.

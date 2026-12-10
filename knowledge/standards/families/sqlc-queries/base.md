---
family: sqlc-queries
languages: [go]
---

# sqlc query authoring family

## Applies to

Reference tools: `sqlc.dev`.

## Clauses

### query-headers-parameterized

Give each query a `-- name: ... :kind` header and parameterize it with `?`, never string-built SQL or `*sql.DB.QueryContext` outside the generated layer.

### hex-id-override

Override binary(16) IDs to the hex-ID type.

### regenerate-never-edit

Regenerate the typed query code via the sqlc task, and never edit generated query code by hand.

### no-tenant-predicate

Keep a `tenant_id` predicate out of every query (connection-level isolation).

### no-cross-feature-joins

Join only within a feature, never into another use case's tables.

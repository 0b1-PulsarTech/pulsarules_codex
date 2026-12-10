```sql
-- database/queries/thing.sql

-- name: InsertThing :one
INSERT INTO things (id, name, owner, stage, created_at)
VALUES (?, ?, ?, ?, ?)
RETURNING *;

-- name: ListThingsByOwner :many
SELECT * FROM things
WHERE owner = ? AND deleted_at IS NULL
ORDER BY created_at DESC;

-- name: UpdateThingStage :execrows
UPDATE things SET stage = ? WHERE id = ?;
```

`sqlc.yaml`:

```yaml
version: "2"
sql:
  - engine: mysql
    schema: database/migrations
    queries: database/queries
    gen:
      go:
        package: dbgen
        out: internal/infra/dbgen
        overrides:
          - column: "things.id"
            go_type: "ids.HexID"
```

Regenerate:

```sh
task -d database sqlc   # writes internal/infra/dbgen/
```

Generate UUIDv7 in Go (`ids.New()`) when the DB has no native generator. IDs are `binary(16)`
overridden to `ids.HexID`/`NullHexID`.

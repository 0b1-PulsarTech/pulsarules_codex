---
family: database
languages: [go]
---

# Database family

## Applies to

Applies to: persistence. Canonical reference stack: `entgo.io/ent`, `atlasgo.io`, `sqlc.dev`,
`github.com/jmattheis/goverter`.

## Clauses

### author-ent-entities

Schema: author entities as `type X struct{ ent.Schema }` with `Fields()`, `Edges()`, `Indexes()`,
and `Mixin()` (UUID, Timestamp, SoftDelete). Do not add a `tenant_id` field when isolation is
connection-level (a tenant DB resolver).

- Forbidden: A `tenant_id` column/mixin or `WHERE tenant_id = ?` on new tables (when isolation is
  connection-level).

- Forbidden: Importing the ent client at runtime (schema is authoring-only).

- Check: Entity uses mixins; no `tenant_id` field/mixin on new tables (connection-level isolation).

### atlas-migrations

Migrations (Atlas, ent is input): generate the diff, review the `.sql` (add a rename step for
column renames), refresh the migration hash, then apply locally. Never edit deployed migrations
or hand-edit the migration sum file.

- Check: Migration generated via Atlas tasks; sum refreshed, not hand-edited.

### one-query-per-header

Queries: write one query per `-- name: QueryName :one|:many|:exec|:execrows` header, parameterized
with `?`. IDs are binary(16) overridden to a hex-ID type; generate UUIDv7 in Go when the DB has no
native generator.

- Check: Query files have proper `-- name: ... :kind` headers; binary(16) IDs overridden.

- Forbidden: `*sql.DB.QueryContext` or string-built SQL outside the generated layer (gosec G201); importing
  generated query code outside `internal/infra/repositories/`.

### regenerate-never-edit

Regenerate the typed query code; never edit it by hand.

- Check: Generated code regenerated, never hand-edited.

- Forbidden: Editing generated query code, generated mapper code, deployed migrations, or the migration sum.

### repository-holds-queries

Repository: hold an unexported `*Queries` (`New(db)`) and a converter. Assert
`var _ <feature>.Repository = (*Repo)(nil)`.

- Check: Repository holds unexported `*Queries`; no generated type escapes a public method.

### goverter-converter

Mapping (goverter): hand-write the converter interface with `//goverter:converter`, output
directives, and `ToEntity`/`FromEntity` methods (use `//goverter:map`/`//goverter:ignore` for
custom/ignored fields and a `//go:generate goverter gen .`). Regenerate the impl; never edit it.

### repository-returns-dtos

Every exported repository method converts rows to domain DTOs before returning; wrap errors with
a DB error mapper (yields not-found / constraint errors; a duplicate-entry helper for idempotent
writers).

- Forbidden: Returning generated row types from an exported repository method.

- Check: SQL errors wrapped via the DB error mapper; repo asserts the consumer interface.

### tenant-db-resolver

The `*sql.DB` comes from the tenant DB resolver when multi-tenant; query logic is identical
regardless, so no `tenant_id` predicate appears in any `.sql`. Single write needs no explicit tx;
multi-write goes through [[transactions]].

### real-db-tests

Tests: real DB via a test factory, `//go:build integration`, same package - never a SQL mock.

- Forbidden: A SQL mock or any in-memory `database/sql` faker.

- Check: No `tenant_id` predicate in any query; repo tests use a real-DB factory with the integration
  tag.

### batch-list-queries

A repository method serving a list MUST batch into one query (`IN (...)`) rather than a use case
 looping per-entity repo calls (N+1). Any request-scoped cache stays request-scoped - never a
 package-level cache, which leaks data across requests and users.

- Forbidden: Cross-feature joins into another use case's tables (call via a facade).

- Forbidden: A use case looping per-entity repo calls where a batched `IN (...)` query would serve the list.

- Forbidden: A package-level or process-global cache for request-scoped data.

- Check: List-serving repository methods batch into one `IN (...)` query; no per-entity-call loop (N+1).

- Check: Any request-scoped cache stays request-scoped; no package-level cache.

### null-stops-at-repository

NULL stops at the repository. A nullable column maps to a value-typed field (ent `Optional()`
 without `.Nillable()`); reach for `.Nillable()` or `sql.Null*` only where NULL means something
 the zero value does not, and convert it before returning - no `*string`/`sql.Null*` reaches a
 use case or entity. This is [[effective-go]]'s zero-value-over-pointer rule at the one boundary
 that genuinely produces nulls.

- Forbidden: A `.Nillable()` field or `sql.Null*` value escaping the repository into a use case or entity.

### migrations-hold-schema-only

A migration MUST hold schema changes only: no `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `TRUNCATE` or `COPY ... FROM`, including
 one inside a `DO` block or behind a `WITH` list or `EXPLAIN`. The one
 exception is reference data the schema cannot work without, marked in the file as
 `-- pulsarules:reference-seed <reason>` (a marker with no reason is itself a finding); the
 `migration-dml` analyzer enforces both. A marker above the first statement covers the whole
 file and every DML statement in it (including a `-- +goose Down` section), otherwise it
 covers the statement that follows it. Any other data change is a backfill
 command, not a migration.

- Forbidden: `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `TRUNCATE` or `COPY ... FROM` in a migration, except a marked reference seed.

### unique-order-by-tiebreak

A sqlc `:one` (with `LIMIT`) or `:many` query MUST end its top-level `ORDER BY` in a unique key:
 a time column gets `, id` after it, so pages and "latest" reads are stable. The
 `sql-order-tiebreak` analyzer flags it; claim, delete and `SKIP LOCKED` batches are exempt.

- Forbidden: A paged or list `ORDER BY` that ends in a time column with no unique tiebreak.

### lock-order

A sqlc query that locks several rows MUST `ORDER BY id` before `FOR UPDATE` or use `SKIP LOCKED`;
 `sql-lock-order` flags it.

### boundary-decoder

A stored-shape change is absorbed in one boundary decoder: an `UnmarshalJSON` (or
 `UnmarshalBSON`) on the boundary type decodes through a local defined type (`type plain T`, so
 the call does not recurse) and upgrades the legacy shape to the current one. Callers never
 branch on the legacy shape. A TypeScript parse function, a Python `from_json` classmethod and a
 Dart `fromJson` factory are the same one boundary.

- Forbidden: A caller that branches on a legacy stored shape instead of the boundary decoder absorbing it.

- Check: A stored-shape change is absorbed in one boundary `UnmarshalJSON`/`fromJson`; no caller branches
  on the legacy shape.

### one-table-per-file

A schema SQL file MUST create one table, named for it, with its indexes and constraints beside
 it. `table-per-file` flags a file under a schema directory, or a `schema.sql`, that creates two
 or more tables; a migration may create several and is not judged.

- Forbidden: A schema SQL file that creates more than one table.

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
    "12": [migration-dml]
    "13": [sql-order-tiebreak]
    "14": [sql-lock-order]
    "16": [table-per-file]
---

# Database

> Schema-as-code (`ent`) -> Atlas migrations -> `sqlc` typed queries -> repositories that convert
> rows to domain DTOs via `goverter` (no generated row types escape) -> errors mapped by a DB error
> wrapper. No raw SQL in handlers/use cases; no `tenant_id` predicate when isolation is
> connection-level.

Applies to: persistence. Canonical reference stack: `entgo.io/ent`, `atlasgo.io`, `sqlc.dev`,
`github.com/jmattheis/goverter`.

{{define "when"}}
- Adding or modifying a database entity (table).
- Writing a `.sql` query or generating migrations.
- Creating or editing a repository.
- Mapping generated rows to domain entities.
{{end}}

{{define "must"}}
1. Schema: author entities as `type X struct{ ent.Schema }` with `Fields()`, `Edges()`, `Indexes()`,
   and `Mixin()` (UUID, Timestamp, SoftDelete). Do not add a `tenant_id` field when isolation is
   connection-level (a tenant DB resolver).
2. Migrations (Atlas, ent is input): generate the diff, review the `.sql` (add a rename step for
   column renames), refresh the migration hash, then apply locally. Never edit deployed migrations
   or hand-edit the migration sum file.
3. Queries: write one query per `-- name: QueryName :one|:many|:exec|:execrows` header, parameterized
   with `?`. IDs are binary(16) overridden to a hex-ID type; generate UUIDv7 in Go when the DB has no
   native generator.
4. Regenerate the typed query code; never edit it by hand.
5. Repository: hold an unexported `*Queries` (`New(db)`) and a converter. Assert
   `var _ <feature>.Repository = (*Repo)(nil)`.
6. Mapping (goverter): hand-write the converter interface with `//goverter:converter`, output
   directives, and `ToEntity`/`FromEntity` methods (use `//goverter:map`/`//goverter:ignore` for
   custom/ignored fields and a `//go:generate goverter gen .`). Regenerate the impl; never edit it.
7. Every exported repository method converts rows to domain DTOs before returning; wrap errors with
   a DB error mapper (yields not-found / constraint errors; a duplicate-entry helper for idempotent
   writers).
8. The `*sql.DB` comes from the tenant DB resolver when multi-tenant; query logic is identical
   regardless, so no `tenant_id` predicate appears in any `.sql`. Single write needs no explicit tx;
   multi-write goes through [[transactions]].
9. Tests: real DB via a test factory, `//go:build integration`, same package - never a SQL mock.
10. A repository method serving a list MUST batch into one query (`IN (...)`) rather than a use case
    looping per-entity repo calls (N+1). Any request-scoped cache stays request-scoped - never a
    package-level cache, which leaks data across requests and users.
11. NULL stops at the repository. A nullable column maps to a value-typed field (ent `Optional()`
    without `.Nillable()`); reach for `.Nillable()` or `sql.Null*` only where NULL means something
    the zero value does not, and convert it before returning - no `*string`/`sql.Null*` reaches a
    use case or entity. This is [[effective-go]]'s zero-value-over-pointer rule at the one boundary
    that genuinely produces nulls.
12. A migration MUST hold schema changes only: no `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `TRUNCATE` or `COPY ... FROM`, including
    one inside a `DO` block or behind a `WITH` list or `EXPLAIN`. The one
    exception is reference data the schema cannot work without, marked in the file as
    `-- pulsarules:reference-seed <reason>` (a marker with no reason is itself a finding); the
    `migration-dml` analyzer enforces both. A marker above the first statement covers the whole
    file and every DML statement in it (including a `-- +goose Down` section), otherwise it
    covers the statement that follows it. Any other data change is a backfill
    command, not a migration.
13. A sqlc `:one` (with `LIMIT`) or `:many` query MUST end its top-level `ORDER BY` in a unique key:
    a time column gets `, id` after it, so pages and "latest" reads are stable. The
    `sql-order-tiebreak` analyzer flags it; claim, delete and `SKIP LOCKED` batches are exempt.
14. A sqlc query that locks several rows MUST `ORDER BY id` before `FOR UPDATE` or use `SKIP LOCKED`;
    `sql-lock-order` flags it.
15. A stored-shape change is absorbed in one boundary decoder: an `UnmarshalJSON` (or
    `UnmarshalBSON`) on the boundary type decodes through a local defined type (`type plain T`, so
    the call does not recurse) and upgrades the legacy shape to the current one. Callers never
    branch on the legacy shape. A TypeScript parse function, a Python `from_json` classmethod and a
    Dart `fromJson` factory are the same one boundary.
16. A schema SQL file MUST create one table, named for it, with its indexes and constraints beside
    it. `table-per-file` flags a file under a schema directory, or a `schema.sql`, that creates two
    or more tables; a migration may create several and is not judged.
{{end}}

{{define "examples"}}
Clause 1 - an ent schema with fields and the shared mixins, and no tenant column when the
tenant is resolved by connection.

```go
package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

type Thing struct{ ent.Schema }

func (Thing) Mixin() []ent.Mixin {
	return []ent.Mixin{UUIDMixin{}, TimestampMixin{}, SoftDeleteMixin{}}
}

func (Thing) Fields() []ent.Field {
	return []ent.Field{field.String("name").NotEmpty()}
}
```

Clauses 5 and 7 - the repository calls the generated query; nothing hand-writes SQL.

```go
func (repo Repo) Get(ctx context.Context, id ids.HexID) (entities.Thing, error) {
	row, err := repo.queries.GetThing(ctx, id)
	if err != nil {
		return entities.Thing{}, dberr.WrapSQLError(err, "thing", id.String())
	}
	return repo.cvt.ToEntity(row), nil
}
```

Clause 13 - a time column alone ties; a unique key after it makes the order total.

```sql
-- bad: two rows with the same occurred_at come back in either order
-- name: GetLatestMovement :one
SELECT * FROM movement WHERE lead_id = $1 ORDER BY occurred_at DESC LIMIT 1;
```

```sql
-- good: id breaks the tie
-- name: GetLatestMovement :one
SELECT * FROM movement WHERE lead_id = $1 ORDER BY occurred_at DESC, id DESC LIMIT 1;
```

Clause 14 - rows locked in id order cannot deadlock each other.

```sql
-- bad: two transactions may lock the rows in different orders
-- name: LockContacts :many
SELECT * FROM contact WHERE id = ANY($1::uuid[]) FOR UPDATE;
```

```sql
-- good: every transaction locks in id order
-- name: LockContacts :many
SELECT * FROM contact WHERE id = ANY($1::uuid[]) ORDER BY id FOR UPDATE;
```

Clause 15 - the legacy `"tags": "a,b"` string is read once, in the decoder.

Bad:

```go
type Settings struct {
	Name string          `json:"name"`
	Tags json.RawMessage `json:"tags"`
}

func (settings Settings) TagList() []string {
	var list []string
	if err := json.Unmarshal(settings.Tags, &list); err != nil {
		return strings.Split(string(settings.Tags), ",")
	}
	return list
}
```

Good:

```go
type Settings struct {
	Name string   `json:"name"`
	Tags []string `json:"tags"`
}

func (settings *Settings) UnmarshalJSON(data []byte) error {
	type plain Settings
	stored := struct {
		plain
		Tags json.RawMessage `json:"tags"`
	}{}
	if err := json.Unmarshal(data, &stored); err != nil {
		return fmt.Errorf("decode settings: %w", err)
	}
	tags, err := decodeTags(stored.Tags)
	if err != nil {
		return err
	}
	*settings = Settings(stored.plain)
	settings.Tags = tags
	return nil
}

func decodeTags(raw json.RawMessage) ([]string, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var list []string
	listErr := json.Unmarshal(raw, &list)
	if listErr == nil {
		return list, nil
	}
	var legacy string
	if err := json.Unmarshal(raw, &legacy); err != nil {
		return nil, fmt.Errorf("decode tags: %w", errors.Join(listErr, err))
	}
	return strings.Split(legacy, ","), nil
}
```

```ts
export function parseSettings(raw: { name: string; tags: string | string[] }): Settings {
  const tags = typeof raw.tags === "string" ? raw.tags.split(",") : raw.tags;
  return { name: raw.name, tags };
}
```

```python
class RawSettings(TypedDict):
    name: str
    tags: str | list[str]


@dataclasses.dataclass(frozen=True)
class Settings:
    name: str
    tags: tuple[str, ...]

    @classmethod
    def from_json(cls, raw: RawSettings) -> "Settings":
        tags = raw["tags"]
        return cls(raw["name"], tuple(tags.split(",")) if isinstance(tags, str) else tuple(tags))
```

```dart
final class Settings {
  const Settings(this.name, this.tags);

  factory Settings.fromJson(Map<String, Object?> json) {
    final tags = json['tags'];
    return Settings(
      json['name']! as String,
      tags is String ? tags.split(',') : (tags! as List<Object?>).cast<String>(),
    );
  }

  final String name;
  final List<String> tags;
}
```

Clause 16 - one table per schema file, so a table's definition has one place to live.

```sql
-- bad: schema/crm.sql holds two tables
CREATE TABLE lead (id uuid PRIMARY KEY);
CREATE TABLE deal (id uuid PRIMARY KEY, lead_id uuid NOT NULL REFERENCES lead (id));
```

```sql
-- good: schema/deal.sql holds deal and its index; lead lives in schema/lead.sql
CREATE TABLE deal (id uuid PRIMARY KEY, lead_id uuid NOT NULL REFERENCES lead (id));
CREATE INDEX deal_lead_id_idx ON deal (lead_id);
```
{{end}}

{{define "forbidden"}}
- A `tenant_id` column/mixin or `WHERE tenant_id = ?` on new tables (when isolation is
  connection-level).
- `INSERT`, `UPDATE`, `DELETE`, `MERGE`, `TRUNCATE` or `COPY ... FROM` in a migration, except a marked reference seed.
- Editing generated query code, generated mapper code, deployed migrations, or the migration sum.
- Returning generated row types from an exported repository method.
- `*sql.DB.QueryContext` or string-built SQL outside the generated layer (gosec G201); importing
  generated query code outside `internal/infra/repositories/`.
- A SQL mock or any in-memory `database/sql` faker.
- Cross-feature joins into another use case's tables (call via a facade).
- Importing the ent client at runtime (schema is authoring-only).
- A use case looping per-entity repo calls where a batched `IN (...)` query would serve the list.
- A package-level or process-global cache for request-scoped data.
- A `.Nillable()` field or `sql.Null*` value escaping the repository into a use case or entity.
- A paged or list `ORDER BY` that ends in a time column with no unique tiebreak.
- A caller that branches on a legacy stored shape instead of the boundary decoder absorbing it.
- A schema SQL file that creates more than one table.
{{end}}

{{define "validation"}}
- [ ] Entity uses mixins; no `tenant_id` field/mixin on new tables (connection-level isolation).
- [ ] Migration generated via Atlas tasks; sum refreshed, not hand-edited.
- [ ] Query files have proper `-- name: ... :kind` headers; binary(16) IDs overridden.
- [ ] Generated code regenerated, never hand-edited.
- [ ] Repository holds unexported `*Queries`; no generated type escapes a public method.
- [ ] SQL errors wrapped via the DB error mapper; repo asserts the consumer interface.
- [ ] No `tenant_id` predicate in any query; repo tests use a real-DB factory with the integration
  tag.
- [ ] List-serving repository methods batch into one `IN (...)` query; no per-entity-call loop (N+1).
- [ ] Any request-scoped cache stays request-scoped; no package-level cache.
- [ ] A stored-shape change is absorbed in one boundary `UnmarshalJSON`/`fromJson`; no caller branches
  on the legacy shape.
{{end}}

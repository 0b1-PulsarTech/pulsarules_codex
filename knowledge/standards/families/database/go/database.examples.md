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

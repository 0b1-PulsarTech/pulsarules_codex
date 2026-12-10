```go
// database/entschema/thing.go
type Thing struct{ ent.Schema }

func (Thing) Fields() []ent.Field {
    return []ent.Field{
        field.String("name").NotEmpty(),
        field.String("owner").Optional(),
        field.Enum("stage").Values("new", "contacted", "won", "lost").Default("new"),
    }
}

func (Thing) Edges() []ent.Edge {
    return []ent.Edge{
        edge.To("events", Event.Type),
    }
}

func (Thing) Indexes() []ent.Index {
    return []ent.Index{
        index.Fields("owner", "stage"),
    }
}

func (Thing) Mixin() []ent.Mixin {
    return []ent.Mixin{
        mixins.UUID{},
        mixins.Timestamp{},
        mixins.SoftDelete{},
    }
}
```

Generate a migration (ent is the input; Atlas produces the SQL):

```sh
task -d database migration:gen DIFF_NAME=add_thing_owner_index
task -d database migration:hash   # refresh atlas.sum; never hand-edit it
task -d database migration:apply
```

For a column rename, add an explicit rename step to the generated `.sql` before hashing.

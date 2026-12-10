```go
// internal/mappers/converter.go
//go:generate goverter gen .
//
//goverter:converter
//goverter:output:file converter_gen.go
//goverter:output:package mappers
type Converter interface {
    ToEntity(row dbgen.Thing) entities.Thing
    FromEntity(thing entities.Thing) dbgen.InsertThingParams

    //goverter:map Stage Stage // field name differs between row and entity
    //goverter:ignore InternalNote // row-only column not surfaced to the domain
}
```

Regenerate:

```sh
task -d apps/<name> mappers   # produces converter_gen.go
```

Use inside the repository:

```go
func (repo *Repo) Get(ctx context.Context, id entities.ID) (entities.Thing, error) {
    row, err := repo.queries.GetThing(ctx, id)
    if err != nil {
        return entities.Thing{}, dberr.WrapSQLError(err, "thing", id)
    }
    return repo.cvt.ToEntity(row), nil
}
```

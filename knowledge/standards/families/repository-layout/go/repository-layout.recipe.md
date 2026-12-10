Per dialect (`internal/infra/repositories/<dialect>/<feature>repo/`):

```go
package thingrepo

import (
    "context"
    "database/sql"

    "example.test/acme/dbgen"
    "example.test/acme/dberr"
    "example.test/acme/entities"
    "example.test/acme/ids"
    "example.test/acme/mappers"
    "example.test/acme/thing"
)

type Repo struct {
    queries *dbgen.Queries
    cvt     mappers.Converter
}

func New(db *sql.DB) *Repo {
    return &Repo{queries: dbgen.New(db), cvt: mappers.Converter{}}
}

var _ thing.Repository = (*Repo)(nil) // compile-time port assertion

func (repo *Repo) Insert(ctx context.Context, entity entities.Thing) (entities.Thing, error) {
    row, err := repo.queries.InsertThing(ctx, dbgen.InsertThingParams{
        ID:    ids.New(),
        Name:  entity.Name,
        Owner: entity.Owner,
    })
    if err != nil {
        return entities.Thing{}, dberr.WrapSQLError(err, "thing", entity.ID)
    }
    return repo.cvt.ToEntity(row), nil
}
```

`di.go` registers both bindings (the interface binding is what use cases consume):

```go
func Register(inj remy.Injector, db *sql.DB) {
    remy.RegisterConstructor(inj, remy.Singleton[*dbgen.Queries],
        func() *dbgen.Queries { return dbgen.New(db) })
    remy.RegisterConstructorArgs1(inj, remy.Factory[*Repo], New)
    remy.RegisterConstructorArgs1(inj, remy.Factory[thing.Repository],
        func(repo *Repo) thing.Repository { return repo })
}
```

goverter converter (hand-written; impl is generated):

```go
// internal/mappers/converter.go
//go:generate goverter gen .
//
//goverter:converter
//goverter:output:file converter_gen.go
type Converter interface {
    ToEntity(row dbgen.Thing) entities.Thing
    FromEntity(thing entities.Thing) dbgen.InsertThingParams
}
```

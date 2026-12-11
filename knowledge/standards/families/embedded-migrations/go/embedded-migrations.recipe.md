```go
// database/migrations/embed_migrations.go
package migrations

import "embed"

//go:embed *.sql
var fs embed.FS

func VersionedMigrationsFS() fs.FS { return fs }
```

The runner (dialect-abstracted):

```go
// internal/migrator/migrator.go
type Dialect interface {
    Placeholder() string
    CurrentRevision(ctx context.Context, db *sql.DB) (string, error)
    Apply(ctx context.Context, db *sql.DB, name, stmt string) error
}

type Migrator struct {
    fs      fs.FS
    dialect Dialect
}

func (migrator Migrator) Apply(ctx context.Context, db *sql.DB) error {
    // read *.sql in order; skip already-applied (CurrentRevision); apply each; record revision
}
```

Gate at startup (migrations are a side effect; only run when asked):

```go
if conf.RunMigrations {
    if err := migrator.New(migrations.VersionedMigrationsFS(), mysqlDialect{}).Apply(ctx, db); err != nil {
        return fmt.Errorf("apply migrations: %w", err)
    }
}
```

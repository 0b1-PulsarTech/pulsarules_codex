{{clauses "domain-imports-inward"}} - the domain names a port; only `internal/bootstrap` imports all three layers.

Bad:

```go
// internal/domain/routing/route.go
package routing

import "example.test/acme/internal/infra/sqliterepo"

func Resolve(store *sqliterepo.Store, key string) (string, error) { return store.Find(key) }
```

Good:

```go
// internal/domain/routing/ports.go
package routing

type Store interface{ Find(key string) (string, error) }
```

```go
// internal/bootstrap/routing.go
package bootstrap

import (
	"example.test/acme/internal/domain/routing"
	"example.test/acme/internal/infra/sqliterepo"
)

func newRouting(store *sqliterepo.Store) routing.Store { return store }
```

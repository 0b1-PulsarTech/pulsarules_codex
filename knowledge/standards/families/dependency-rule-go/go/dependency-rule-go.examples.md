Clause 1 - the domain imports the standard library and its own ports only.

Bad:

```go
package usecases

import (
	"database/sql"
	"net/http"
)

type Create struct {
	db     *sql.DB
	client *http.Client
}
```

Good:

```go
package usecases

import "context"

type Repository interface {
	Insert(ctx context.Context, name string) error
}

type Create struct{ repo Repository }

func NewCreate(repo Repository) Create { return Create{repo: repo} }
```

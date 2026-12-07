{{clauses "repo-constructor"}} - a repository exports its constructor and the type it returns, with no exported field or
raw-query method; the layer above reads it through its own port.

Bad:

```go
package thingrepo

import "database/sql"

type Repo struct{ DB *sql.DB }

func (repo *Repo) RawQuery(query string) (*sql.Rows, error) { return repo.DB.Query(query) }
```

Good:

```go
package thingrepo

import "database/sql"

type Repo struct{ db *sql.DB }

func New(db *sql.DB) *Repo { return &Repo{db: db} }
```

{{clauses "public-surface"}} - a library under `pkg/` exposes a public API and keeps the rest under `internal/`; it
starts nothing.

```go
// pkg/billing/client.go
package billing

type Transport interface{ Do(request []byte) ([]byte, error) }

type Client struct{ transport Transport }

func New(transport Transport) *Client { return &Client{transport: transport} }
```

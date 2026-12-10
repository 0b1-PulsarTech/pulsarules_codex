Clauses 3 to 5 - validate at the boundary, never log the credential, never build SQL by hand.

Bad:

```go
func find(db *sql.DB, req *http.Request, name string) (*sql.Rows, error) {
	slog.Info("lookup", "authorization", req.Header.Get("Authorization"))
	return db.Query("select id from things where name = '" + name + "'")
}
```

Good:

```go
func (handlers Handlers) Find(ctx context.Context, name string) (Thing, error) {
	if name == "" || len(name) > maxNameLen { // boundary: use cases assume valid input
		return Thing{}, apperr.BadRequest("name", "invalid length")
	}
	return handlers.usecase.Find(ctx, name)
}

func (repo Repo) Find(ctx context.Context, name string) (Thing, error) {
	row, err := repo.queries.FindThing(ctx, name)
	if err != nil {
		return Thing{}, fmt.Errorf("find thing: %w", err)
	}
	return toEntity(row), nil
}
```

Clause 10 - a secret never reaches a log or print call.

Bad:

```go
func report(apiKey string) {
	slog.Info("client ready", "key", apiKey)
	fmt.Println("using", apiKey)
}
```

Good:

```go
func report(apiKey string) {
	slog.Info("client ready", "key_length", len(apiKey))
	fmt.Println("using a key of length", len(apiKey))
}
```

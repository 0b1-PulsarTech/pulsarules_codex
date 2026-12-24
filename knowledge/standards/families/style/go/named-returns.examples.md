A `defer` needs the name to do its job:

```go
func (repo Repo) Insert(ctx context.Context, in Lead) (out Lead, err error) {
    var tx Tx
    tx, err = repo.base.BeginTx(ctx)
    if err != nil {
        return Lead{}, fmt.Errorf("begin: %w", err)
    }
    // A *sql.Tx answers ErrTxDone once committed, which is no failure; err is reachable only because
    // it is named.
    defer func() {
        if undoErr := tx.Rollback(); !errors.Is(undoErr, sql.ErrTxDone) {
            err = errors.Join(err, undoErr)
        }
    }()

    // ...
    if err = tx.Commit(); err != nil {
        return Lead{}, fmt.Errorf("commit: %w", err)
    }
    return out, nil
}
```

Two results of one type: the names are the documentation.

```go
func (window Window) Bounds() (low, high int64) // not (int64, int64)
```

Assign, do not re-declare. Both forms compile; only the second says what happens:

```go
ctx, span := tracer.Start(ctx, "repo.Insert") // ctx is reassigned, and nothing says so

var span trace.Span
ctx, span = tracer.Start(ctx, "repo.Insert")  // the reassignment is on the page
```

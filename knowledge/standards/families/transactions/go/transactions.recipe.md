Form A - simple `Transactioner` (one repo, a couple of writes). The repo swaps its queries onto the
tx and returns a finisher:

```go
func (repo *Repo) BeginTx(ctx context.Context, opts *sql.TxOptions) (tx.OnFinishFunc, error) {
    tx, err := repo.db.BeginTx(ctx, opts)
    if err != nil {
        return nil, fmt.Errorf("begin tx: %w", err)
    }
    saved := repo.queries
    repo.queries = repo.queries.WithTx(tx)
    return func(commit bool) error {
        repo.queries = saved
        if commit {
            return tx.Commit()
        }
        if undoErr := tx.Rollback(); undoErr != nil && !errors.Is(undoErr, sql.ErrTxDone) {
            return undoErr
        }
        return nil
    }, nil
}

var _ tx.Transactioner = (*Repo)(nil)
```

Use case (defer keyed on the named return error):

```go
func (uc UseCase) Move(ctx context.Context, in MoveInput) (moved entities.Thing, err error) {
    var onFinish tx.OnFinishFunc
    onFinish, err = uc.repo.BeginTx(ctx, nil)
    if err != nil {
        return entities.Thing{}, fmt.Errorf("begin tx: %w", err)
    }
    defer func() { err = errors.Join(err, onFinish(err == nil)) }()

    moved, err = uc.repo.UpdateStage(ctx, in.ID, in.Stage)
    if err != nil {
        return entities.Thing{}, fmt.Errorf("update stage: %w", err)
    }
    if err = uc.events.Publish(ctx, thing.Moved(in.ID, in.Stage)); err != nil {
        return entities.Thing{}, fmt.Errorf("publish event: %w", err)
    }
    return moved, nil
}
```

Form B - unit-of-work `Tx` port for multi-step flows: the repo's `Begin(ctx)` returns a domain `Tx`
interface (declared by the consuming use case) exposing only the writes it performs plus
`Commit`/`Rollback`. Register a tx-carrying repo as a `Factory`, never a singleton.

Isolation options and retry on serialization failure:

```go
onFinish, err := uc.repo.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
```

```go
policy := backoff.Policy{
    MaxAttempts: 5,
    BaseDelay:   50 * time.Millisecond,
    IsRetryable: func(err error) bool {
        var pgErr *pgconn.PgError
        return errors.As(err, &pgErr) && pgErr.Code == "40001" // retry the whole tx, not the statement
    },
}
_, err := backoff.Do(ctx, policy, func(ctx context.Context) (entities.Ledger, error) {
    return uc.Move(ctx, in) // re-runs BeginTx and every statement inside it
})
```

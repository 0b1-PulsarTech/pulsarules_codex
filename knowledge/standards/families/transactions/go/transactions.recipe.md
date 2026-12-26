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

The finisher is safe to call after a commit: `Rollback` then returns `sql.ErrTxDone`, which it
ignores. So the use case defers the rollback and commits as its last step. A panic, an early return
and a failed commit all leave through the deferred rollback:

```go
func (uc UseCase) Move(ctx context.Context, in MoveInput) (moved entities.Thing, err error) {
    var onFinish tx.OnFinishFunc
    onFinish, err = uc.repo.BeginTx(ctx, nil)
    if err != nil {
        return entities.Thing{}, fmt.Errorf("begin tx: %w", err)
    }
    defer func() { err = errors.Join(err, onFinish(false)) }()

    moved, err = uc.repo.UpdateStage(ctx, in.ID, in.Stage)
    if err != nil {
        return entities.Thing{}, fmt.Errorf("update stage: %w", err)
    }
    if err = uc.events.Publish(ctx, thing.Moved(in.ID, in.Stage)); err != nil {
        return entities.Thing{}, fmt.Errorf("publish event: %w", err)
    }
    if err = onFinish(true); err != nil {
        return entities.Thing{}, fmt.Errorf("commit tx: %w", err)
    }
    return moved, nil
}
```

A finisher that takes the error instead (`func(outcome error) error`, commit on nil) is not safe to
call twice: the deferred rollback call runs after the commit, and in a joined scope it dooms the
owner's transaction, so a success fails. Settle it once, in a function deferred directly with `&err` that
recovers, rolls back and panics again (see the `Settle` example below).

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
_, err := backoff.Do(ctx, policy, func(ctx context.Context) (entities.Thing, error) {
    return uc.Move(ctx, in) // re-runs BeginTx and every statement inside it
})
```

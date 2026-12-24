{{clauses "defer-rollback"}} - the `defer` only rolls back and the commit is the last step, so a panic inside
`apply` cannot commit a half-done transaction.

Bad:

```go
func (uc UseCase) Move(ctx context.Context, in MoveInput) (err error) {
	var onFinish tx.OnFinishFunc
	onFinish, err = uc.repo.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { err = errors.Join(err, onFinish(err == nil)) }()
	return uc.apply(ctx, in)
}
```

Good:

```go
func (uc UseCase) Move(ctx context.Context, in MoveInput) (err error) {
	var onFinish tx.OnFinishFunc
	onFinish, err = uc.repo.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() { err = errors.Join(err, onFinish(false)) }()
	if err = uc.apply(ctx, in); err != nil {
		return fmt.Errorf("apply move: %w", err)
	}
	if err = onFinish(true); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}
```

{{clauses "unit-of-work-tx-port"}} - the adapter's `Rollback` returns nil after a `Commit`.

Bad:

```go
func (unit unitOfWork) Rollback() error { return unit.sqlTx.Rollback() }
```

Good:

```go
func (unit unitOfWork) Rollback() error {
	if undoErr := unit.sqlTx.Rollback(); undoErr != nil && !errors.Is(undoErr, sql.ErrTxDone) {
		return fmt.Errorf("rollback tx: %w", undoErr)
	}
	return nil
}
```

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

{{clauses "defer-rollback"}} - a finisher that takes the error, where nil commits. The deferred call runs after the
commit, so splitting it fails a joined scope that did nothing wrong.

Bad:

```go
func (uc UseCase) Move(ctx context.Context, in MoveInput) (err error) {
	var finish func(outcome error) error
	finish, err = uc.repo.BeginScope(ctx)
	if err != nil {
		return fmt.Errorf("begin scope: %w", err)
	}
	defer func() { err = errors.Join(err, finish(errRollback)) }()
	if err = uc.apply(ctx, in); err != nil {
		return fmt.Errorf("apply move: %w", err)
	}
	return finish(nil)
}
```

Good:

```go
var errPanicked = fmt.Errorf("abandoned by a panic: %w", errRollback)

type Scope struct{ finish func(outcome error) error }

func (scope *Scope) Settle(outcome *error) {
	if cause := recover(); cause != nil {
		// The panic is the report: a rollback error has no caller left to reach.
		_ = scope.finish(errPanicked)
		panic(cause)
	}
	*outcome = scope.finish(*outcome)
}

func (uc UseCase) Move(ctx context.Context, in MoveInput) (err error) {
	var scope *Scope
	scope, err = uc.repo.OpenScope(ctx)
	if err != nil {
		return fmt.Errorf("open scope: %w", err)
	}
	defer scope.Settle(&err)
	if err = uc.apply(ctx, in); err != nil {
		return fmt.Errorf("apply move: %w", err)
	}
	return nil
}
```

`recover` works only because `Settle` is the deferred function itself; inside a wrapping closure it
returns nil and the panic commits.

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

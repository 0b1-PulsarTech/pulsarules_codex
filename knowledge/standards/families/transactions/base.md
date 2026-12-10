---
family: transactions
languages: [go]
---

# Transactions family

## Applies to

Reference tools: `sqlc` `Queries.WithTx`; a small tx helper package.

## Clauses

### one-tx-for-multi-write

Run any use case doing two or more writes (including a business write plus its outbox event) in exactly one transaction - either all land or none.
A single write uses the implicit per-statement transaction.

### outbox-in-same-tx

Publish the outbox event in the same transaction as the business write (see [[eventing-outbox]]).

### simple-transactioner

Form A (simple `Transactioner`, one repo, a couple of writes): the repo's `BeginTx` swaps its `*Queries` onto the tx and returns a finisher `func(commit bool) error` that restores the saved queries and commits or rolls back.
Assert `var _ tx.Transactioner = (*Repo)(nil)`.

### defer-finisher

In the use case, drive commit-on-success / rollback-on-error with `defer` keyed on the named return error: `defer func() { err = errors.Join(err, onFinish(err == nil)) }()`.

### unit-of-work-tx-port

Form B (multi-step flows): the repo's `Begin(ctx)` returns a domain `Tx` interface (declared by the consuming use case) exposing only the writes it performs plus `Commit`/`Rollback`.

### fold-rollback-error

Fold the rollback error with `errors.Join`; ignore `sql.ErrTxDone` on rollback.

### factory-not-singleton

Register a tx-carrying repo as a `Factory`, never a singleton (it holds swap-in-place or tx state).

### test-commit-and-rollback

Cover commit and rollback paths with integration tests against a real DB.

### isolation-and-retry

Use `BeginTx(ctx, opts *sql.TxOptions)`'s options: `SELECT ... FOR UPDATE` when reading rows the same transaction will modify (prevents lost-update races), and `Serializable` for money/ledger operations, never default/`ReadCommitted` isolation for a money/ledger write without one of them.
On a Postgres serialization failure (SQLSTATE `40001`), retry the whole transaction, never just the failing statement, using the same bounded `Policy` shape as [[retry-backoff]] (`IsRetryable` matching `40001`, backoff waiting on context).

### no-leaked-tx-handles

Return neither `*dbgen.Queries` nor `*sql.Tx` from a repository, and never hold a transaction open across an HTTP/gRPC call or slow external I/O.

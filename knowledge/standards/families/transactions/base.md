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

### defer-rollback

In the use case, `defer` the rollback as soon as the transaction begins: `defer func() { err = errors.Join(err, onFinish(false)) }()`.
Commit explicitly as the last step of the success path, `err = onFinish(true)`; after a commit the deferred rollback does nothing.
A panic leaves the named error nil, so a `defer` that commits on `err == nil` commits a half-done transaction.
A finisher that takes the error and commits on nil (`func(error) error`) MUST NOT be split into a commit call and a deferred rollback call: the deferred call still runs after the commit, and on a joined scope it dooms the owner's transaction.
Settle it in one function deferred directly with the error's address (`defer scope.Settle(&err)`): it recovers, rolls back and panics again, and otherwise finishes with the error.

- Forbidden: A commit inside a `defer` that the named error alone selects (`onFinish(err == nil)`, `onFinish(err)`, or `tx.Commit()` under `if err == nil`).
- Forbidden: A deferred rollback call plus a commit call on a finisher that takes the error.
- Check: Every transaction defers its rollback and commits on the success path, or settles in a directly deferred function that recovers.

### unit-of-work-tx-port

Form B (multi-step flows): the repo's `Begin(ctx)` returns a domain `Tx` interface (declared by the consuming use case) exposing only the writes it performs plus `Commit`/`Rollback`.
The use case defers `Rollback` and calls `Commit` last, so `Rollback` returns nil after a `Commit`.

### fold-rollback-error

Fold the rollback error with `errors.Join`; ignore `sql.ErrTxDone` on rollback.

### factory-not-singleton

Register a tx-carrying repo as a `Factory`, never a singleton (it holds swap-in-place or tx state).

### test-commit-and-rollback

Cover commit and rollback paths, a panic in the middle of the transaction included, with integration tests against a real DB.

### isolation-and-retry

Use `BeginTx(ctx, opts *sql.TxOptions)`'s options: `SELECT ... FOR UPDATE` when reading rows the same transaction will modify (prevents lost-update races), and `Serializable` for money/ledger operations, never default/`ReadCommitted` isolation for a money/ledger write without one of them.
On a Postgres serialization failure (SQLSTATE `40001`), retry the whole transaction, never just the failing statement, using the same bounded `Policy` shape as [[retry-backoff]] (`IsRetryable` matching `40001`, backoff waiting on context).

### no-leaked-tx-handles

Return neither `*dbgen.Queries` nor `*sql.Tx` from a repository, and never hold a transaction open across an HTTP/gRPC call or slow external I/O.

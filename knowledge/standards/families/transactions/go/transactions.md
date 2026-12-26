---
id: transactions
name: Transactions
description: Any use case doing two or more writes runs them in one transaction; the outbox event commits in the same transaction.
tags:
    - go
    - database
dependencies:
    - database
    - eventing
target: rules/infra/transactions.md
analyzers:
    - deferred-commit
enforced_by:
    "defer-rollback": [deferred-commit]
---

# Transactions

> Any use case doing two or more writes (including a business write plus its outbox event) runs them
> in one transaction - either all land or none do. A single write uses the implicit per-statement
> transaction. The outbox event commits in the same transaction (see [[eventing-outbox]]).

## Applies to

## When

- A use case performs more than one write/update/delete.
- Writing business state and an outbox event together.
- Implementing a unit-of-work `Tx` port.

## Clauses

### one-tx-for-multi-write

### outbox-in-same-tx

### simple-transactioner

### defer-rollback

Fact: The `deferred-commit` analyzer reports a deferred commit that the named error alone selects, on the value any transaction begin call returns (`BeginTx`, `BeginScope`, `Begin`).

### unit-of-work-tx-port

### fold-rollback-error

### factory-not-singleton

### test-commit-and-rollback

### isolation-and-retry

### no-leaked-tx-handles

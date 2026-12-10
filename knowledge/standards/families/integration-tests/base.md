---
family: integration-tests
languages: [go]
---

# Integration tests family

## Applies to

Reference tools: a DB test factory; an E2E engine factory; `bufconn`.

## Clauses

### real-database-repo-tests

Test a repository against a real database through a factory behind `//go:build integration`, never a SQL mock, an in-memory `database/sql` faker or a black-box `_test` package.

### engine-factory-e2e

Boot the real server for E2E through the engine factory and `TestMain`, so `NewEngine(t)` gives a fresh DB and server.

### grpc-on-bufconn

Run gRPC E2E on `bufconn`, with auth shared via the runner context.

### wait-by-readiness

Never `time.Sleep` for readiness; the engine factory returns only when ready.

### isolate-tests

Isolate each test's DB with no cross-test global state, and `t.Cleanup` every started goroutine.

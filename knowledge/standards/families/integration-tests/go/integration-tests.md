---
id: integration-tests
name: Integration tests & E2E harness
description: Repo tests against a real DB via a test factory behind //go:build integration; E2E in a separate module boots the real server via an engine factory + TestMain; gRPC on bufconn; no time.Sleep.
tags:
    - go
    - testing
dependencies:
    - testing
target: patterns/testing/integration-tests.md
---

# Integration tests & E2E harness

> Repository tests against a real DB via a test factory behind `//go:build integration` (never a SQL
> mock); E2E tests in a separate `test/integration/` module that boots the real server via a test
> engine factory + `TestMain`; gRPC E2E on `bufconn`; no `time.Sleep`; per-test DB isolation via
> `t.Cleanup`.

## Applies to

## When

- Writing repository tests against a real database.
- Writing end-to-end tests that exercise the booted HTTP/gRPC server.
- Building fixtures or a test harness.

## Clauses

### real-database-repo-tests

### engine-factory-e2e

### grpc-on-bufconn

### wait-by-readiness

### isolate-tests

---
id: testing
target: rules/process/testing.md
name: Testing
description: Colocated same-package tests (no black-box _test packages), one _test.go per source file, table-driven with slice testCases / row testCase (never tt) covering success and every failure path, deterministic time via testing/synctest (never a now func() clock-injection field, never time.Sleep), repository tests against a real DB behind //go:build integration (never a SQL mock), E2E boots the real server via a test engine factory + TestMain, mockgen mocks.
tags:
    - go
    - testing
analyzers:
    - time-discipline
    - missing-test-mirror
    - field-chain-compare
enforced_by:
    "colocated": [missing-test-mirror]
---

# Testing

> Colocated same-package tests (no black-box `_test` packages), one `_test.go` per source file,
> table-driven with `testCases`/`testCase` covering success and every failure path, deterministic
> time via `testing/synctest` (never a `now func()` clock-injection field, never `time.Sleep`),
> repository tests against a real DB behind `//go:build integration` (never a SQL mock), E2E via a
> test engine factory + `TestMain`, `mockgen` mocks.

## Words

- scope: all test code
- pair: `foo_test.go` beside `foo.go`, in the same package (never a black-box `<pkg>_test`), so it reaches unexported helpers
- port: an interface
- mock: generate the mock with `//go:generate mockgen` into `_mock_test.go` (same package)
- mock_noun: a `mockgen` mock
- unit: package
- helper: a `<pkg>test` helper package (`httpwraptest.NewReader(ctx).WithQuery(k, v).WithBody(x)`)
- cases: testCases
- case: testCase
- bad_names: `tt` or `tests`
- row: the fields are `name`, the input, `want` and `wantErr`
- title: the `t.Run` name
- group: test function
- group_ex: `TestParseStatus`, or `TestType_Method` for one method
- errors: errors
- how: with `errors.Is` for a sentinel and `errors.As` for a type
- parallel: with `t.Parallel()` on the outer test and each inner `t.Run`
- clock_field: `now func() time.Time` (or similar) field
- fake_clock: `testing/synctest`: run the body in `synctest.Test(t, func(t *testing.T){ ... })`, where the fake clock advances `time.Now`, `time.Sleep` and timers with no real wait and `synctest.Wait()` blocks until goroutines settle
- sleep: `time.Sleep`
- grpc_inmem: `bufconn`
- bubble_bad: `httptest.NewServer` or `NewTLSServer` inside a `synctest.Test` bubble
- bubble_good: inside a bubble use `httptest.NewTestServer`
- clock_short: `testing/synctest`
- clock: a small injected `Clock` interface (`Now`/`Since`/`After`/`NewTicker`)
- direct: `time.*`
- clock_check: an injected `Clock`
- await: the engine factory returns only when ready
- release: each test gets its own DB, and `t.Cleanup` stops its goroutines
- db_gate: guarded by `//go:build integration` and colocated in the repo package
- db_setup: `TestMain` builds the factory once; each test gets a fresh DB via `factory.NewDB(t)` (auto `t.Cleanup`).
- db_check: behind `//go:build integration`
- e2e_each: They live under a separate `test/integration/` module; `TestMain` builds a test engine factory (connection factory, migration runner, a test-server builder wiring the injector and bootstrap), and each test calls `NewEngine(t)` for a fresh DB and server.
- task: goroutine
- barrier: a shared unbuffered `start` channel (`close(start)` releases them)
- owner: package
- owns: a worker, pool or relay
- proof: every goroutine it started exits (`go.uber.org/goleak`'s `VerifyTestMain`/`VerifyNone` is one way)
- whole: one `got != want`, printed with `%+v`
- doc: the test name
- runner: `go test ./...` (with `-tags=integration` for repository and end-to-end tests)
- volatile: `ID` and `UpdatedAt`
- post_avoid: `cmp.Diff` or `reflect.DeepEqual`

## Applies to

## When

- Writing unit tests for business logic.
- Writing repository tests against a real database.
- Writing end-to-end tests that exercise the booted server.
- Testing an HTTP handler's round-trip under deterministic time.
- Building fixtures or mocking a dependency.

## Clauses

### colocated

Fact: Shared fakes and helpers live in a `<pkg>_test.go` named after the package.
`missing-test-mirror` checks it for Go once `extensions` lists `.go`; types-only, `main.go`, `doc.go`, `ports.go`, `errors.go`, `models.go`, generated and mock files are skipped.
Forbidden: A black-box `<pkg>_test` package.
Check: Tests are same-package and colocated; no black-box `_test` packages.

### fakes

Fact: Hand-rolled fakes follow [[colocated-mocks]].
Place every `//go:generate` directive after the import block, never before `package`.
Forbidden: A `//go:generate` directive before `package`.

### shared-fixture

### table-driven

Fact: Helpers call `t.Helper()` first and accept `testing.TB`.

### group-names

### every-failure

### raise-assert

N/A: A Go test checks an `error` value; a `panic` is never an error kind, so no raise assertion exists.

### parallel

### fake-time

Forbidden: `os.Exit` in a test.

### injected-clock

### no-sleep-wait

Forbidden: Cross-test shared state through globals; a package-level `var db = ...`.
Check: Each test has its own DB and `t.Cleanup` stops its goroutines.

### real-db

### e2e-engine

Check: End-to-end tests use the engine factory and `TestMain`.

### e2e-post-state

Fact: The matcher compares with `got != want` as in [[types#whole-compare]], so a reflection diff is never needed.

### e2e-case

### grpc-bufconn

### fixture-builders

Fact: A builder's `With*` methods return a new builder and the chain ends in `Build()`; absence is `WithoutExpiration()`, never a zero `time.Time` or nil argument.

### race-barrier

Fact: Run these under `go test -race`.

### shutdown-proof

Fact: `testing/synctest` governs goroutines inside its bubble but proves nothing about a `Stop()` that leaves goroutines running outside one.

### bubble-http-server

### bubble-sleep

### whole-compare

Fact: Its branches also push the test over the complexity cap.
The comparison rules, including `time.Time` normalisation and the non-comparable fallback, are [[types#whole-compare]].

### no-test-comments

### no-ui-framework

N/A: A Go test imports `testing` and no widget framework such as `flutter_test`.

### run-suite

Check: The suite passes before the change is reported done.
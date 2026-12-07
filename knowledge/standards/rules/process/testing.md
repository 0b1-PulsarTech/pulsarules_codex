---
id: testing
name: Testing
description: Colocated same-package tests (no black-box _test packages), one _test.go per source file, table-driven with slice testCases / row testCase (never tt) covering success and every failure path, deterministic time via testing/synctest (never a now func() clock-injection field, never time.Sleep), repository tests against a real DB behind //go:build integration (never a SQL mock), E2E boots the real server via a test engine factory + TestMain, mockgen mocks.
tags:
    - go
    - testing
analyzers:
    - time-discipline
    - missing-test-mirror
    - field-chain-compare
---

# Testing

> Colocated same-package tests (no black-box `_test` packages), one `_test.go` per source file,
> table-driven with `testCases`/`testCase` covering success and every failure path, deterministic
> time via `testing/synctest` (never a `now func()` clock-injection field, never `time.Sleep`),
> repository tests against a real DB behind `//go:build integration` (never a SQL mock), E2E via a
> test engine factory + `TestMain`, `mockgen` mocks.

Applies to: all test code.

{{define "when"}}
- Writing unit tests for business logic.
- Writing repository tests against a real database.
- Writing end-to-end tests that exercise the booted server.
- Testing an HTTP handler's round-trip under deterministic time.
- Building fixtures or mocking a dependency.
{{end}}

{{define "must"}}
1. Tests live in the same package as the code under test (no black-box `<pkg>_test`), colocated as
   `foo_test.go` next to `foo.go`, so they can reach unexported helpers. One `_test.go` per source
   file, name-matched; shared fakes/helpers live in a `<pkg>_test.go` named after the package.
   `missing-test-mirror` checks it for Go once `extensions` lists `.go`; types-only, `main.go`,
   `doc.go`, `ports.go`, `errors.go`, `models.go`, generated and mock files are skipped.
2. Unit tests do no I/O (no DB, network, disk, real sleeps). Depend through an interface and pass a
   fake; generate mocks with `//go:generate mockgen` to `_mock_test.go` (same package). Hand-roll a
   mock only for <= 2 methods (see colocated-mocks pattern). Do not copy a multi-method fake/builder
   into every test package: put a shared fixture builder/fake in a `<pkg>test` helper package
   (e.g. `httpwraptest.NewReader(ctx).WithQuery(k, v).WithBody(x)`) imported by the tests that need it;
   the >2-methods -> `mockgen` rule still governs behavioral dependency mocks. Place every
   `//go:generate` directive after the import block, never before `package`.
3. Unit-test shape: table-driven by default. The slice is `testCases`, the row variable is `testCase`
   (NEVER `tt`/`tests`); fields are `name`, input, `want`, `wantErr`. Cover the success path and every
   failure/error branch (`errors.Is`/`errors.As` for sentinels). Name locals descriptively - never
   bare `i`/`n`/`e`. `t.Parallel()` on the outer test and each inner `t.Run`; helpers call
   `t.Helper()` first and accept `testing.TB`.
4. Deterministic time: code under test never reads the wall clock or sleeps just so a test can pass,
   and you NEVER add a `now func() time.Time` (or similar) field merely to seam time in tests. Drive
   timing-dependent behaviour (TTL/expiry, backoff, debounce, ticker, timeout) with `testing/synctest`
   (stable in Go 1.25; target 1.27): run the body in `synctest.Test(t, func(t *testing.T){ ... })`,
   where the bubble's fake clock advances `time.Now`/`time.Sleep`/timers with no real wait and
   `synctest.Wait()` blocks until goroutines settle. Domain/use-case/worker code that needs richer
   time takes a small injected `Clock` interface (`Now`/`Since`/`After`/`NewTicker`), never direct
   `time.*`.
5. Repository tests are real-DB round-trips via a test factory, guarded by `//go:build integration`,
   colocated in the repo package. `TestMain` builds the factory once; each test gets a fresh DB via
   `factory.NewDB(t)` (auto `t.Cleanup`). Never a SQL mock.
6. End-to-end tests live under a separate `test/integration/` module. `TestMain` builds a test engine
   factory with a connection factory, a migration runner, and a test-server builder that wires the
   injector + bootstrap and builds the server. Each test calls `NewEngine(t)` for a fresh DB + server.
7. gRPC E2E: boot the gRPC server on a `bufconn` listener alongside HTTP; share auth via a shared
   runner context.
8. Use immutable, chainable fixture builders and composed fixture sets.
9. Never `time.Sleep` to wait for readiness (the engine factory returns only when ready); every test
   isolates its own DB; stop goroutines via `t.Cleanup`. Run `go test -tags=integration ./...` for
   repo/E2E.
10. Concurrency / race tests need a release barrier or they are vacuous. A test asserting
    race-freedom or at-most-once semantics MUST gate every goroutine on a shared unbuffered `start`
    channel and `close(start)` to release them simultaneously, so they genuinely contend. Without
    the barrier the goroutines can run serially and the test passes even against broken code. Assert
    the observable invariant (exactly one winner, no double effect) and run these under
    `go test -race`.
11. `testing/synctest` governs goroutines inside its bubble but proves nothing about a `Stop()` that
    leaves goroutines running outside one. A package that owns a worker, pool, or relay MUST prove
    its shutdown releases every goroutine it started; `go.uber.org/goleak`'s
    `VerifyTestMain`/`VerifyNone` is one way to satisfy this.
12. An HTTP round-trip test that runs inside a `synctest.Test` bubble builds its server with
    `httptest.NewTestServer(t, handler)` (Go 1.27), never `httptest.NewServer`/`NewTLSServer`.
    `NewTestServer` serves over an in-memory network the bubble can see; the older constructors bind
    a real loopback socket, whose I/O the bubble does not count as durably blocked, so the fake clock
    never advances and the test deadlocks rather than failing. This is a lighter tool than the E2E
    engine factory of #6, not a replacement for it: use it for handler-level round-trips, and keep
    the booted-server harness where real wiring is what is under test.
13. Inside a bubble, sleep with `synctest.Sleep(delay)` rather than writing `time.Sleep(delay)`
    followed by `synctest.Wait()`; `Sleep` is exactly that pair, and the hand-written version races
    on whether the system under test has settled before the assertion reads it.
14. Assert a comparable result with one `got != want` against a complete `want` value, printed with
    `%+v`, never a chain of field checks: the chain skips the fields nobody listed, and its
    branches push the test over the complexity cap. The comparison rules, including `time.Time`
    normalisation and the non-comparable fallback, are [[types#whole-compare]].
15. Every language follows the Go colocation rule: one test file beside each source file, named for
    it. Python is `foo_test.py` beside `foo.py` (set pytest `python_files` to `*_test.py`; the
    `test_foo.py` prefix is not the house name); TypeScript and JavaScript are `foo.test.ts` beside
    `foo.ts`; a Svelte component test follows TypeScript, `Card.test.ts` beside `Card.svelte`.
    `missing-test-mirror` checks the files named in its `extensions`, flags a source whose test is
    not beside it, and flags a test under a separate `tests/`, `test/` or `__tests__/` tree or with
    the `test_` prefix; `conftest.py`, `__init__.py` and `.d.ts` files are skipped. Dart is the one
    named exception, a toolchain fact: `dart test` requires its tests under `test/`, so Dart keeps
    the mirrored layout of [[dart-testing]].
{{end}}

{{define "examples"}}
Table-driven unit test (slice `testCases`, row `testCase`, `t.Parallel()` outer + inner, success and
every failure branch):

```go
func TestParseStatus(t *testing.T) {
    t.Parallel()

    testCases := []struct {
        name    string
        input   string
        want    Status
        wantErr error
    }{
        {"draft", "draft", StatusDraft, nil},
        {"unknown", "xyz", "", ErrUnknownStatus},
    }
    for _, testCase := range testCases {
        t.Run(testCase.name, func(t *testing.T) {
            t.Parallel()
            got, err := ParseStatus(testCase.input)
            if !errors.Is(err, testCase.wantErr) {
                t.Fatalf("err = %v, want %v", err, testCase.wantErr)
            }
            if got != testCase.want {
                t.Fatalf("got = %v, want %v", got, testCase.want)
            }
        })
    }
}
```

Deterministic time with `testing/synctest` (a fake clock advances only when every goroutine is
blocked; no real sleep, no clock or `now func()` argument):

```go
synctest.Test(t, func(t *testing.T) {
    start := time.Now()
    debouncer := NewDebouncer(quiet)
    debouncer.Push("a")
    debouncer.Push("b")
    <-debouncer.Fired() // blocking here lets the fake clock jump to the quiet deadline
    if got := time.Since(start); got != quiet {
        t.Fatalf("fired after %v, want %v", got, quiet)
    }
})
```

Colocation per language (clause 15):

```text
bad (Python)                      good (Python)
  billing/invoice.py                billing/invoice.py
  tests/test_invoice.py             billing/invoice_test.py

bad (TypeScript, Svelte)          good (TypeScript, Svelte)
  src/invoice.ts                    src/invoice.ts
  src/__tests__/invoice.test.ts     src/invoice.test.ts
  src/Card.svelte                   src/Card.svelte
  tests/Card.spec.ts                src/Card.test.ts
```
{{end}}

{{define "forbidden"}}
- A Python, TypeScript, JavaScript or Svelte test under a separate `tests/`, `test/` or
  `__tests__/` tree, or a Python test named `test_foo.py`, instead of beside its source.
- Black-box `<pkg>_test` packages.
- Naming the table slice/row `tests`/`tt` (use `testCases`/`testCase`); bare loop-index locals
  (`i`/`n`/`e`).
- A `now func() time.Time` (or other clock-injection) field added just to seam time - drive a fake
  clock with `testing/synctest` instead.
- A SQL mock or any in-memory `database/sql` faker.
- Copy-pasting a multi-method fake/builder into each test package instead of a shared `<pkg>test` helper.
- A `//go:generate` directive placed before `package` (it goes after the import block).
- `time.Sleep` in tests; `os.Exit` in tests.
- A race / at-most-once test with no `close(start)` release barrier - it can pass against broken code.
- Package-level `var db = ...`; cross-test shared state via globals.
- Tests touching real external systems without isolation (use interfaces + fakes).
- A worker/pool/relay package with a shutdown path and no test proving every started goroutine
  actually exits.
- `httptest.NewServer`/`NewTLSServer` inside a `synctest.Test` bubble - the real socket deadlocks
  the bubble; use `httptest.NewTestServer(t, handler)`.
- A hand-written `time.Sleep(delay)` + `synctest.Wait()` pair where `synctest.Sleep(delay)` says it.
{{end}}

{{define "validation"}}
- [ ] Tests are same-package and colocated; no black-box `_test` packages; one `_test.go` per source
  file.
- [ ] Python, TypeScript and Svelte tests sit beside their source as `foo_test.py` / `foo.test.ts`;
  only Dart keeps a `test/` tree.
- [ ] Unit tests do no I/O; dependencies faked via interfaces/`mockgen`.
- [ ] Table-driven: slice `testCases`, row `testCase` (not `tt`/`tests`); success and every failure
  path covered; `t.Parallel()` outer + inner; helpers use `t.Helper()`; descriptive locals.
- [ ] Timing-dependent behaviour tested via `testing/synctest` (no `time.Sleep`, no `now func()`
  clock-injection field); richer time needs an injected `Clock`.
- [ ] Repo tests use a real-DB factory + `//go:build integration`; no SQL mock.
- [ ] E2E uses the engine factory + `TestMain`; gRPC on `bufconn`.
- [ ] Fixtures used; per-test DB isolation; `t.Cleanup` for goroutines.
- [ ] Concurrency / at-most-once tests gate goroutines on a `close(start)` barrier and run under
  `-race`.
- [ ] A package owning a worker, pool, or relay proves its shutdown releases every goroutine it
  started.
- [ ] HTTP round-trips inside a bubble use `httptest.NewTestServer`; no real-socket server is
  constructed inside `synctest.Test`.
- [ ] In-bubble sleeps use `synctest.Sleep`, not a hand-written `time.Sleep` + `synctest.Wait`.
- [ ] A comparable result is asserted with one `got != want` against a complete `want`.
{{end}}

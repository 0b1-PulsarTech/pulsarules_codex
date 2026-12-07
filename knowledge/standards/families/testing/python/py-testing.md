---
id: py-testing
target: rules/process/py-testing.md
name: Python testing
go_counterpart: testing
description: Colocated foo_test.py beside foo.py, table-driven pytest parametrize cases named test_cases and test_case covering success and every failure kind, a frozen clock instead of a sleep or a clock argument, whole-value assertions, real-database repository tests, and proof that shutdown releases every task.
tags:
    - python
    - testing
analyzers:
    - missing-test-mirror
---

# Python testing

> One `foo_test.py` beside each `foo.py`; table-driven `pytest.mark.parametrize` cases named
> `test_cases` and `test_case` covering the success path and every failure kind; a frozen clock,
> never a real wait or a clock argument added to seam time; one whole-value assertion;
> real-database repository tests; proof that a shutdown releases every task.

## Words

- scope: every `*_test.py` file in a Python project
- pair: `foo_test.py` beside `foo.py`, never `test_foo.py`
- port: a small `Protocol`
- mock: build the mock from the protocol (`create_autospec(Store, instance=True)`)
- mock_noun: an autospec mock
- unit: file
- helper: one `conftest.py` or helper module
- cases: test_cases
- case: test_case
- bad_names: `tt`, `tests` or `cases`
- row: a row has `name`, `input`, `want` and `want_error`
- title: the parametrize id
- group: test function or class
- group_ex: `test_parse_price`, or a `TestInvoice` class
- errors: py-errors
- how: whole
- raise_assert: `pytest.raises`
- raise_noun: raise
- parallel: in parallel (`pytest-xdist`)
- clock_field: `now: Callable[[], datetime]` argument
- fake_clock: a frozen clock (`time-machine` or `freezegun`: `traveller.shift(seconds)`), with async waits on a fake event-loop clock
- sleep: `time.sleep` or `asyncio.sleep` wait
- clock_short: a frozen clock
- await: await the task or advance the frozen clock
- release: a fixture finalizer releases each task, server and connection
- db_gate: kept in `foo_integration_test.py` beside the source and selected by a marker
- db_setup: A session-scoped fixture builds the factory once and each test gets a fresh database.
- db_check: behind a marker
- e2e_each: An engine fixture yields it; each test gets a fresh database.
- task: task
- barrier: one shared `asyncio.Event` (or `threading.Barrier`)
- owner: module
- owns: a task, a thread or a pool
- proof: after `close()` no task of its own is pending (`asyncio.all_tasks()`) and no thread is alive
- whole: one `assert got == want`
- doc: the parametrize id
- runner: `pytest`

## Applies to

Fact: The Python analogue of [[testing]]. `-race` and `testing/synctest` have no counterpart: the interpreter lock leaves no data race to detect, and a frozen clock is the bubble's counterpart.

## When

- Writing a unit test for a Python function, class or module.
- Adding a source file that has no test beside it.
- Testing a function that can fail with more than one error kind.
- Testing expiry, backoff, debounce, a timer or a retry.
- Writing a repository or end-to-end test.

## Clauses

### colocated

Fact: Set pytest `python_files` to `*_test.py`.
Forbidden: A test named `test_foo.py`, or under a separate `tests/` tree.

### fakes

### shared-fixture

### table-driven

Fact: Go's `testCases` and `testCase` are cast per [[py-style#casing]].

### group-names

### every-failure

### raise-assert

### parallel

### fake-time

### injected-clock

N/A: `time-machine` freezes `datetime.now()`, so no clock object is injected.

### no-sleep-wait

### real-db

### e2e-engine

### grpc-bufconn

N/A: `bufconn` is Go's in-memory gRPC listener; an end-to-end test here boots its server through the engine fixture.

### fixture-builders

N/A: A frozen `dataclass` copied with `dataclasses.replace` is built inline, so no builder type exists.

### race-barrier

### shutdown-proof

### bubble-http-server

N/A: `httptest.NewTestServer` is a Go `synctest` bubble helper; a frozen clock needs no in-memory network.

### bubble-sleep

N/A: `synctest.Sleep` is a Go bubble call; `traveller.shift(seconds)` is its counterpart here.

### whole-compare

### no-test-comments

### no-ui-framework

N/A: `package:flutter_test` is a Dart widget-test package; `pytest` is the one runner here.

### run-suite

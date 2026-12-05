---
id: py-testing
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

Applies to: every `*_test.py` file in a Python project. The Python analogue of [[testing]]; the
shared colocation clause is [[testing]] clause 15. The Go names `testCases` and `testCase` are cast
as `test_cases` and `test_case`, the identifier casing [[py-style]] requires; the rule they carry
(never `tt`, `tests`, `cases`) is unchanged. Go's `-race`, `testing/synctest` bubble and
`httptest.NewTestServer` clauses are not restated: the interpreter lock leaves no data race to
detect, and a frozen clock is the bubble's counterpart.

{{define "when"}}
- Writing a unit test for a Python function, class or module.
- Adding a source file that has no test beside it.
- Testing a function that can fail with more than one error kind.
- Testing expiry, backoff, debounce, a timer or a retry.
- Writing a repository or end-to-end test.
{{end}}

{{define "must"}}
1. One `foo_test.py` beside each `foo.py`, named for it, never `test_foo.py` and never a separate
   `tests/` tree. Set pytest `python_files` to `*_test.py`. A test imports the unit by its public
   name; `conftest.py` and `__init__.py` are skipped by the mirror check.
2. A unit test does no I/O: no network, disk, database or real wait. Depend on a small `Protocol`
   and pass a fake. Hand-write a fake only up to 2 methods; past 2 build the mock from the
   protocol (`create_autospec(Store, instance=True)`), never a multi-method fake copied into each
   test file. A shared fixture lives in one `conftest.py` or helper module, not in every test.
3. Default to a table-driven shape. The collection is `test_cases`, the row variable is
   `test_case`, NEVER `tt`, `tests` or `cases`; a row has `name`, `input`, `want` and
   `want_error`, and `name` is the parametrize id, so a failing row is identifiable by name alone.
   Name locals descriptively, never `i`, `n` or `e`.
4. Cover the success path and every failure path a unit can produce. A function that returns one
   of several error kinds (see [[py-errors]]) gets at least one row per kind, asserted on the
   returned error whole, never one "returns some error" assertion that would pass for the wrong
   kind. `pytest.raises` is for a broken-invariant raise only.
5. Run independent tests in parallel (`pytest-xdist`) and keep each free of shared state; a test
   that shares state is isolated by a fixture, not serialised by a global.
6. Deterministic time: code under test never reads the wall clock or sleeps just so a test can
   pass, and you NEVER add a `now: Callable[[], datetime]` argument only to seam time in a test.
   Freeze and advance the clock (`time-machine` or `freezegun`: `traveller.shift(seconds)`) and
   drive async waits with a fake event-loop clock. Domain and worker code reads time through
   `datetime.now()` and `time.sleep()` that the frozen clock controls, never a clock argument or
   field added only to seam time (the analyzer flags it, as it flags `now func() time.Time` in Go).
7. Never sleep to wait for readiness or for an effect: await the task or advance the frozen clock.
   Every test isolates its own state, and every task, server and connection a test starts is
   released by a fixture finalizer.
8. Repository tests are real-database round-trips from a fixture factory, kept in a separate
   `foo_integration_test.py` beside the source and selected by a marker; never a SQL mock. A
   session-scoped fixture builds the factory once and each test gets a fresh database. End-to-end
   tests boot the real server through one engine fixture that yields only when ready.
9. A concurrency or at-most-once test needs a release barrier or it is vacuous. Gate every task on
   one shared `asyncio.Event` (or `threading.Barrier`), release them together, then assert the
   observable invariant (exactly one winner, no double effect). Without the barrier the tasks can
   run in sequence and pass against broken code.
10. A module that owns a task, a thread or a pool proves its shutdown: after `close()` no task of
    its own is pending (`asyncio.all_tasks()` is empty) and no thread is alive.
11. Assert a result whole: one `assert got == want` against a complete `want`, never a chain of
    field asserts that skips the fields nobody listed. A test function and its helpers carry no
    comment beyond a directive (`test-comment`); the parametrize id is the documentation.
{{end}}

{{define "examples"}}
Clauses 3, 4 and 11 - a table with one row per error kind, asserted whole.

```python
import pytest

from acme.price import InvalidJSON, InvalidShape, parse_price

test_cases = (
    pytest.param('{"cents": 5}', (5, None), id="valid"),
    pytest.param("{", (None, InvalidJSON()), id="bad json"),
    pytest.param("{}", (None, InvalidShape()), id="bad shape"),
)


@pytest.mark.parametrize(("raw", "want"), test_cases)
def test_parse_price(raw: str, want: tuple) -> None:
    assert parse_price(raw) == want
```

Clause 6 - a frozen clock instead of a real wait.

Bad:

```python
import time


def test_expires() -> None:
    cache = Cache(ttl_seconds=1)
    cache.put("k", "v")
    time.sleep(2)
    assert cache.get("k")[0] is None
    assert cache.get("k")[1] is not None
```

Good:

```python
import time_machine

from acme.cache import Cache, Expired


def test_expires() -> None:
    with time_machine.travel(0, tick=False) as traveller:
        cache = Cache(ttl_seconds=1)
        cache.put("k", "v")
        traveller.shift(2)
        assert cache.get("k") == (None, Expired())
```

Clause 9 - a release barrier so the tasks genuinely contend.

```python
import asyncio

from acme.claims import Claims


async def test_exactly_one_claim_wins() -> None:
    claims = Claims()
    start = asyncio.Event()

    async def attempt() -> bool:
        await start.wait()
        return claims.take("slot")

    tasks = [asyncio.create_task(attempt()) for _ in range(8)]
    start.set()
    results = await asyncio.gather(*tasks)
    assert results.count(True) == 1
```
{{end}}

{{define "forbidden"}}
- A test named `test_foo.py`, or under a separate `tests/` tree; a source file with no test beside it.
- Naming the table or its row `tt`, `tests` or `cases`; bare loop-index locals.
- A single "returns some error" assertion standing in for coverage of several error kinds.
- A `now` argument or field added just to seam time; a real `time.sleep` or `asyncio.sleep` wait in
  a test.
- A SQL mock or an in-memory database faker; real external systems with no isolation.
- A multi-method fake copied into each test file instead of an autospec mock.
- A race or at-most-once test with no shared release barrier.
- A module that owns tasks or threads with no test proving its shutdown releases them.
- A chain of field asserts where one whole-value `assert` says it; a comment inside a test.
{{end}}

{{define "validation"}}
- [ ] Each source file has a `foo_test.py` beside it; pytest `python_files` is `*_test.py`.
- [ ] Unit tests do no I/O; a fake has at most 2 methods, a larger one is an autospec mock.
- [ ] Tables use `test_cases` and `test_case`, never `tt` or `tests`; every error kind has a row.
- [ ] Time is driven by a frozen clock; no real wait.
- [ ] Repository tests use a real database behind a marker; no SQL mock.
- [ ] Concurrency tests gate every task on a shared barrier.
- [ ] An owner of tasks or threads has a test proving its shutdown.
- [ ] Results are asserted whole; tests carry no comments.
{{end}}

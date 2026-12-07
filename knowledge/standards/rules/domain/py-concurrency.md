---
id: py-concurrency
name: Concurrency - Python
go_counterpart: concurrency
description: Task and thread ownership with cancellation discipline for Python asyncio and threads - no fire-and-forget create_task, TaskGroup fan-out, a cancel-first-class worker loop that never swallows CancelledError, bounded queues and limits, and every lock and thread released by its owner.
tags:
    - python
    - concurrency
---

# Concurrency - Python

> Every task and thread has one owner that awaits or joins it; cancellation is never swallowed;
> fan-out runs in a `TaskGroup` and is bounded; worker loops exit on a stop signal and pace through
> an injected clock; queues are bounded; every lock is held for the smallest scope.

Applies to: any asyncio or threaded Python code. The Python analogue of [[concurrency]]: a task is
the goroutine's counterpart, `asyncio.CancelledError` the `context.Context`'s cancellation. Go's
`-race` clause is not restated as written, because CPython ships no race detector; its reading is
clause 9, and the proof of shutdown lives in [[py-testing]]. Go's `context.Context`-first parameter
has no Python form for asyncio (clause 2). Async ownership is also stated in [[py-style#await-owned]]
and the TypeScript form in [[ts-concurrency]].

{{define "when"}}
- Creating a task, starting a thread or fanning out work.
- Working with `asyncio.Queue`, `asyncio.Lock`, `threading.Lock` or a thread pool.
- Designing a long-running worker, poller or relay loop.
- Propagating or honoring cancellation and timeouts.
- Starting background work that must outlive the request that triggered it.
- Defining or reading a `ContextVar`.
{{end}}

{{define "must"}}
1. Every task and thread has exactly one owner that knows when it stops: the caller awaits it,
   an `asyncio.TaskGroup` owns it, or a thread is `join`ed or run by a pool the owner shuts down.
   No fire-and-forget: a bare `asyncio.create_task(job())` keeps no reference, so the loop may
   collect it midway and its failure is never seen. Lint with ruff `RUF006`, `ASYNC` and `B`.
2. Make every blocking or I/O function `async def` so cancellation reaches it. asyncio delivers
   cancellation to the task itself (`CancelledError` at the next `await`), so no `ctx` first
   parameter exists in Python and none is invented; a blocking thread function takes a
   `stop: threading.Event` first. Never store a stop `Event` on an object that does not own the
   thread it stops.
3. Propagate the caller's task: never start a fresh root `asyncio.run` from inside a running loop
   or a request handler. Bound a call with `async with asyncio.timeout(seconds)` and always leave
   the block normally so the deadline is cancelled. Never catch `CancelledError` without
   re-raising it.
4. Fan out with `asyncio.TaskGroup` (`group.create_task(...)`); it cancels the siblings on the
   first failure and waits for the rest. Return a failure as a result (see [[py-errors]]); an
   `ExceptionGroup` only crosses the group as the framework boundary demands.
5. A long-running worker loops `while not stop.is_set()` (or until cancelled) and paces itself by
   awaiting the injected `Clock`, never `time.sleep` in a coroutine and never a bare busy loop.
   Make every wait cancellable. A loop that lives and dies with the process carries a comment
   naming that reason, `# pulsarules:process-lifetime <reason>`, the marker [[concurrency]]
   clause 5 uses for Go's `time.Tick`.
6. Document who ends each queue. Hand items through a bounded `asyncio.Queue(maxsize=n)` or
   `queue.Queue(maxsize=n)`, default to a bound, and let the sole producer end it: call
   `queue.shutdown()` (3.13) or put one sentinel per consumer, so consumers drain in-flight
   items. A consumer reads with `await queue.get()` and never polls.
7. Guard shared state with `asyncio.Lock` or `threading.Lock` used as `async with` / `with`, held
   for the smallest scope, and never call a user callback or `await` an unrelated call while
   holding it. Own the lock as an attribute of the object whose state it guards. `RLock` only
   where re-entry is unavoidable.
8. A supervised worker loop is restarted by its parent after a failure. A broad
   `except Exception` is sanctioned at exactly two boundaries: the worker supervisor and the
   transport's error middleware (see [[py-errors]]); anywhere else it hides a bug, and
   `CancelledError` and `KeyboardInterrupt` (`BaseException`) are never caught there.
9. CPython has no `-race` equivalent, so the clause becomes a stronger test duty. The GIL does not
   make a read, an `await` and a write on shared state atomic, and a free-threaded build removes
   even the bytecode-level guarantee. Prove ordering under [[py-testing#race-barrier]] with a release
   barrier, run tests with `-X dev` and `-W error` so a never-awaited coroutine or a "Task
   exception was never retrieved" fails the suite, and treat any such warning as a bug.
10. Work that must outlive its request is owned by a worker-level `TaskGroup` or a
    `dict[key, asyncio.Task]` held by the worker; keep the `Task`, the cancel capability
    (`task.cancel()`), never the request's task group, and never spawn it from the request's own
    group, which cancels it when the request ends.
11. A `ContextVar` is the context key: declare it once, private and `Final`, in the module that
    owns the value (`_request_id: Final = ContextVar[str]("request_id")`), and expose it only
    through that module's get and set functions. A bare string key into a shared dict, or a
    `ContextVar` imported and written by other modules, lets keys collide. The name is immutable
    and the value is per-context, so [[py-style#no-top-level-state]] holds.
12. Hand off without blocking the producer through a coalescing wake: set an `asyncio.Event`
    (setting it twice is one pending wake) or `queue.put_nowait` and handle `QueueFull` by
    dropping or persisting, never by growing an unbounded buffer. For durable async dispatch use
    a bounded, key-sharded pool: bounded queues are the backpressure and per-key sharding keeps a
    key ordered.
13. For work that must outlive its request, `asyncio.create_task` already copies the current
    `contextvars` values into the new task, so trace and request values survive without a
    `WithoutCancel` equivalent. Create the task from the worker's own group so it outlives the
    request that carried those values.
14. Cap simple bounded fan-out with `asyncio.Semaphore(n)` around the call, or
    `ThreadPoolExecutor(max_workers=n)` for threads, never an unbounded gather over an input of
    unknown size.
15. Register cancellation-triggered cleanup with `try`/`finally`, `async with` or
    `contextlib.AsyncExitStack`, or `task.add_done_callback(cleanup)`, never a task whose whole
    body is `await event.wait()` followed by the cleanup: that is the fire-and-forget shape
    clause 1 forbids in its most common disguise.
16. When a caller must tell why work ended, cancel with a message, `task.cancel(msg="shutdown")`,
    and read it from `CancelledError.args` at the boundary; a deadline surfaces as `TimeoutError`
    from `asyncio.timeout`, and both are wrapped into a domain error (see [[py-errors]]) where
    callers branch on them. A plain `task.cancel()` stays correct where no caller inspects why.
{{end}}

{{define "examples"}}
Clauses 1, 3 and 4 - one owner per task, a bounded deadline, fan-out in a TaskGroup.

Bad:

```python
import asyncio


async def start(handler):
    asyncio.create_task(handler.run())
    try:
        await handler.wait()
    except asyncio.CancelledError:
        pass
```

Good:

```python
import asyncio


async def fan_out(jobs: list) -> None:
    async with asyncio.timeout(30):
        async with asyncio.TaskGroup() as group:
            for job in jobs:
                group.create_task(job.do())
```

Clauses 5 and 8 - a worker that exits on cancel and paces through the injected clock.

Bad:

```python
import time


async def run(handler):
    while True:
        await handler.run()
        time.sleep(1)
```

Good:

```python
async def run(handler, clock, every: float) -> None:
    try:
        while True:
            await handler.run()
            await clock.sleep(every)
    finally:
        await handler.close()
```

Clause 11 - the context key is private to the owning module.

Bad:

```python
REQUEST_STATE = {}


def remember(key: str, value: str) -> None:
    REQUEST_STATE[key] = value
```

Good:

```python
from contextvars import ContextVar
from typing import Final

_request_id: Final = ContextVar[str]("request_id")


def set_request_id(value: str) -> None:
    _request_id.set(value)


def request_id() -> str:
    return _request_id.get()
```
{{end}}

{{define "forbidden"}}
- `asyncio.create_task(...)` with no kept reference and no `TaskGroup` owner; a thread started and
  never joined.
- Catching `CancelledError` or `BaseException` without re-raising it.
- `time.sleep` or any blocking call inside a coroutine; a worker loop that ignores cancellation.
- A fresh root `asyncio.run` inside a running loop or a request handler.
- A stop `Event` or a task group stored on an object that does not own it.
- An unbounded `asyncio.Queue()` or `queue.Queue()`, or an unbounded `gather` over unknown input.
- A task whose only job is to await an event and then clean up.
- A blocking producer hand-off (`await queue.put(v)` that stalls the caller) where a coalescing
  wake fits.
- Background work spawned from the live request's task group.
- A string-keyed shared dict or a foreign-written `ContextVar` as a context key.
- A broad `except Exception` outside a worker supervisor or the transport error middleware.
- Shipping a "coroutine was never awaited" or "Task exception was never retrieved" warning.
{{end}}

{{define "validation"}}
- [ ] Every task and thread has one owner that awaits or joins it; no bare `create_task`.
- [ ] Every blocking function is `async def` or takes a stop `Event`; `CancelledError` is re-raised.
- [ ] Fan-out runs in a `TaskGroup`, is bounded, and cancels the siblings on the first failure.
- [ ] Every worker loop exits on stop or cancel and waits through the injected clock.
- [ ] Every queue is bounded and has one producer that ends it.
- [ ] Every lock is held for the smallest scope with no callback under it.
- [ ] Tests run with `-X dev -W error` and a release barrier proves the ordering.
- [ ] Background work owns its group and is not spawned from the request's group.
{{end}}

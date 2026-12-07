---
id: py-concurrency
target: rules/domain/py-concurrency.md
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

## Words

- scope: any asyncio or threaded Python code
- rule: py-concurrency
- unit: task and thread
- ends: stops
- owners: the caller awaits it, an `asyncio.TaskGroup` owns it, or a thread is `join`ed or run by a pool the owner shuts down
- unowned: `asyncio.create_task(...)` with no kept reference and no `TaskGroup` owner; a thread started and never joined
- cancel_name: a stop `Event`
- no_store: an object that does not own the thread it stops
- cancel_check: is `async def` or takes a stop `Event` first
- token: task
- root: `asyncio.run`
- timeout: `async with asyncio.timeout(seconds)`
- release: always leave the block normally so the deadline is cancelled
- release_bad: a timeout block not left normally
- fanout: `asyncio.TaskGroup` (`group.create_task(...)`)
- fanout_short: `TaskGroup`
- loop: loops `while not stop.is_set()` or until cancelled
- pace: an `await` on the injected `Clock`
- bad_pace: `time.sleep` in a coroutine or a bare busy loop
- clock_test: a frozen clock, see [[py-testing]]
- exit: stop or cancel
- pace_short: the injected `Clock`
- marker_where: on or directly above the loop
- queue: queue
- sender: producer
- queue_default: a bounded `asyncio.Queue(maxsize=n)` or `queue.Queue(maxsize=n)`
- guard: an `asyncio.Lock` or `threading.Lock` used as `async with` or `with`
- catch: A broad `except Exception`
- transport: the transport's error middleware (see [[py-errors]])
- transport_short: the transport error middleware
- race_bad: Shipping a "coroutine was never awaited" or "Task exception was never retrieved" warning
- race_short: `-X dev -W error` and a release barrier
- cancel_cap: a worker-level `TaskGroup` or a `dict[key, asyncio.Task]` held by the worker (`task.cancel()`), never the request's task group
- signal: set an `asyncio.Event`, or `queue.put_nowait` and drop or persist on `QueueFull`
- pool: pool
- bg_short: a task created from the worker's own group
- key_form: a private `Final` `ContextVar` declared once in the module that owns the value and exposed only through that module's get and set functions
- key_bad: a string key into a shared dict or a `ContextVar` written by other modules
- limiter: `asyncio.Semaphore(n)` around the call, or `ThreadPoolExecutor(max_workers=n)` for threads
- unbounded: an unbounded `gather` over input of unknown size
- cleanup: `try`/`finally`, `async with` or `contextlib.AsyncExitStack`, or `task.add_done_callback(cleanup)`
- waiter: task
- cause: cancel with a message (`task.cancel(msg="shutdown")`)
- cause_read: `CancelledError.args` at the boundary
- plain: A plain `task.cancel()`

## Applies to

Fact: The Python analogue of [[concurrency]]: a task is the goroutine's counterpart, `asyncio.CancelledError` the `context.Context`'s cancellation.
CPython ships no race detector, so [[py-concurrency#race-proof]] is a test duty, proved in [[py-testing]].

## When

- Creating a task, starting a thread or fanning out work.
- Working with `asyncio.Queue`, `asyncio.Lock`, `threading.Lock` or a thread pool.
- Designing a long-running worker, poller or relay loop.
- Propagating or honoring cancellation and timeouts.
- Starting background work that must outlive the request that triggered it.
- Defining or reading a `ContextVar`.

## Clauses

### owner

Fact: A bare `asyncio.create_task(job())` keeps no reference, so the loop may collect it midway and its failure is never seen.
Lint with ruff `RUF006`, `ASYNC` and `B`.

### cancel-param

Override: Make every blocking or I/O function `async def` so cancellation reaches it.
asyncio delivers `CancelledError` at the next `await`, so Python has no `ctx` first parameter.
A blocking thread function takes a `stop: threading.Event` first.
Why: Cancellation reaches the task itself, so there is no token to pass.

### propagate

Fact: Never start `asyncio.run` inside a running loop, and never catch `CancelledError` without re-raising it.
Forbidden: Catching `CancelledError` or `BaseException` without re-raising it.

### fan-out

Fact: Return a failure as a result (see [[py-errors]]); an `ExceptionGroup` only crosses the group as the framework boundary demands.

### worker-loop

Fact: Make every wait cancellable.

### process-lifetime

### queue-ownership

Fact: End it with `queue.shutdown()` (3.13) or one sentinel per consumer.
A consumer reads with `await queue.get()` and never polls.
Forbidden: An unbounded `asyncio.Queue()` or `queue.Queue()`.
Check: Every queue is bounded and has one producer that ends it.

### shared-state

Fact: Never `await` an unrelated call while holding it.
Own the lock as an attribute of the object whose state it guards; `RLock` only where re-entry is unavoidable.
Check: Every lock is held for the smallest scope with no callback under it.

### supervisor-recover

Fact: `CancelledError` and `KeyboardInterrupt` (`BaseException`) are never caught there.

### race-proof

Override: CPython has no `-race` equivalent, so the clause becomes a stronger test duty.
The GIL does not make a read, an `await` and a write atomic, and a free-threaded build removes even bytecode atomicity.
Prove ordering under [[py-testing#race-barrier]] with a release barrier, and run tests with `-X dev` and `-W error` so a never-awaited coroutine or a "Task exception was never retrieved" fails the suite.
Why: There is no detector, so the proof moves into the test.

### outlive-cancel

### hand-off

### outlive-ctx

Override: `asyncio.create_task` already copies the current `contextvars` values into the new task, so trace and request values survive without a `WithoutCancel` equivalent.
Create the task from the worker's own group so it outlives the request.
Why: Task creation copies the context, so only the owning group matters.
Forbidden: Background work spawned from the live request's task group.

### context-key

Fact: The name is immutable and the value is per-context, so [[py-style#no-top-level-state]] holds.

### bounded-fanout

### cancel-cleanup

Forbidden: A task whose only job is to await an event and then clean up.

### cancel-cause

Fact: A deadline surfaces as `TimeoutError`; wrap both into a domain error (see [[py-errors]]).

### timer-owner

Fact: The owner cancels its periodic task (`task.cancel()` and await) on shutdown.

### effect-cleanup

N/A: Python has no `$effect`; cleanup is [[py-concurrency#cancel-cleanup]].

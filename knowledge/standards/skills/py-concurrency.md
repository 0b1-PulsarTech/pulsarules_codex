---
id: py-concurrency
name: Python concurrency
---

Python concurrency governs task and thread ownership in asyncio and threaded Python: no
fire-and-forget `create_task`, `TaskGroup` fan-out, `CancelledError` never swallowed, worker loops
that exit on stop and wait through an injected clock, bounded queues and limits, and every lock
held for the smallest scope. Reach for it whenever you create a task, start a thread, write a
worker loop, or design a queue. It is the Python analogue of this repo's `concurrency`; the proof
of shutdown lives in `py-testing`.

The rules below are the composed py-concurrency rule.

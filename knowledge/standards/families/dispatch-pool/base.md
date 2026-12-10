---
family: dispatch-pool
languages: [go]
---

# Dispatch pool family

## Clauses

### nonblocking-notify

Signal through a coalescing non-blocking `Notify` (a `select` with a `default`), never a blocking `ch <- struct{}{}`, so the commit path never blocks on a worker.

### bounded-queues

Bound every per-worker queue and make the ctx-guarded send the only backpressure and cancel point, never an unbounded queue or a `Notify` that grows a slice.

### sole-sender-closes

Let only the drain loop (the sole sender) close the queues, after `loop` returns, never a worker; the workers drain their buffers, then `Run` returns the wrapped `ctx.Err()`.

### stable-key-sharding

Shard by a stable hash so one key always lands on the same worker (never two, which loses per-key ordering) while different keys parallelize.

### no-silent-drops

Block (backpressure) or persist when the work is durable, never dropping silently on a full queue; drop only a genuinely coalescible signal (like the wake itself).

### retry-and-isolate

Retry each item by policy and isolate it with `recover()`; a short `Pull` batch ends the drain.

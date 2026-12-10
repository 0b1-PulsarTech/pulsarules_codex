---
family: event-sink-worker
languages: [go]
---

# Event sink and worker family

## Clauses

### supervised-ctx-worker

Supervise a worker with a `ctx.Done()` exit, never `time.Sleep` pacing.

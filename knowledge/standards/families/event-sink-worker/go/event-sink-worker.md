---
id: event-sink-worker
name: Event sink & worker
description: A relay worker claims due outbox rows and fans out to idempotent Sink[T] consumers; dedupe is a DB unique-index hit; the worker is supervised; ephemeral fan-out uses a subscription hub.
tags:
    - go
    - eventing
    - concurrency
dependencies:
    - eventing
    - concurrency
composes:
    - observer-subscription
    - retry-backoff
target: patterns/infra/event-sink-worker.md
---

# Event sink & worker

> The relay worker `Run(ctx)` claims due outbox rows on a ticker + `ctx.Done()` and fans out to
> idempotent `Sink[DomainEvent]` consumers; dedupe is a DB unique-index hit on
> `unique(sink, idempotency_key)` recorded in the same tx as the enrich/insert; the worker is
> supervised (`recover()` only at that boundary). Ephemeral fan-out uses a subscription hub.

## Applies to

## When

- Building a relay/worker that drains an outbox.
- Implementing an idempotent sink (notification, enrichment, projection).
- Choosing durable outbox vs ephemeral in-process fan-out.

## Clauses

### supervised-ctx-worker

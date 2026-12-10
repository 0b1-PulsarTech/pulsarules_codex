---
id: dispatch-pool
name: Dispatch pool
description: A bounded, keyed worker pool woken by a coalescing non-blocking trigger - producers Notify without blocking, a drain loop pulls batches from storage and shards each item to a fixed worker by key (same key ordered, different keys parallel), bounded queues give backpressure, and cancel drains in-flight work.
tags:
    - go
    - concurrency
dependencies:
    - concurrency
    - eventing
target: patterns/infra/dispatch-pool.md
---

# Dispatch pool

> Decouple "something happened" from "work it off" without blocking the producer. A producer signals
> a coalescing `Notifier` (a non-blocking send onto a buffered-by-one channel); a `Pool` drives N
> workers, drains due items from storage in batches on each wake, and shards each item to a fixed
> worker by a stable key hash so a key's items keep order while different keys run in parallel.
> Bounded per-worker queues are the backpressure; on context cancel the drain loop (the sole sender)
> closes the queues so each worker finishes its buffered items before `Run` returns.

## Applies to

## When

- A producer must hand off work (send/receive a message, process an event) without blocking on the
  worker - the commit path stays fast and the work drains asynchronously.
- Work must be ordered per entity (per conversation, per contact) but parallel across entities.
- A durable backlog in storage must be drained to empty on each wake, with backpressure when workers
  fall behind.

## Clauses

### nonblocking-notify

### bounded-queues

### sole-sender-closes

### stable-key-sharding

### no-silent-drops

### retry-and-isolate

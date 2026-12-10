---
id: observer-subscription
name: Observer with a subscription handle
description: Every subscriber gets a handle whose idempotent Close is tied to its ctx by context.AfterFunc; the hub holds open subscriptions strongly, never blocks Emit and closes each channel once under its lock; weak.Pointer is only a leak guard behind the same handle.
tags:
    - go
    - concurrency
dependencies:
    - concurrency
target: patterns/architecture/observer-subscription.md
---

# Observer with a subscription handle

> Every subscriber gets a handle. `Close` is idempotent and is tied to the subscriber's ctx by
> `context.AfterFunc`. The hub holds open subscriptions strongly. `Emit` never blocks. The channel
> closes exactly once, under the hub's lock. `weak.Pointer` is only a leak guard behind the same
> handle: it answers who keeps whom alive, never when the subscription ends.

## Applies to

## When

- An in-process observer/registry where subscribers come and go (live streams, presence, typing).
- Ephemeral fan-out where the stream must end promptly when the subscriber's ctx ends.

## Clauses

### subscription-handle

### close-once-under-lock

### emit-never-blocks

### callback-outside-lock

### weak-leak-guard-only

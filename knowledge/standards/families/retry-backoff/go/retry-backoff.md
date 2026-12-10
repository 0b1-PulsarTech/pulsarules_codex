---
id: retry-backoff
name: Retry & backoff
description: An injected Policy wrapped as a Decorator over a port; retry only retryable errors; backoff waits on context; only retry writes with an idempotency key.
tags:
    - go
    - resilience
dependencies:
    - concurrency
target: patterns/infra/retry-backoff.md
---

# Retry & backoff

> A `Policy{MaxAttempts, BaseDelay, MaxDelay, Jitter, IsRetryable}` injected at bootstrap and
> wrapped as a Decorator over a port; retry only retryable errors (429/5xx/network, not
> 4xx/validation); backoff waits on context, never `time.Sleep`; only retry writes with an
> idempotency key.

## Applies to

## When

- A sender/port can fail transiently (429, 5xx, network timeout).
- Wrapping a provider adapter, webhook delivery, or external call.
- An operation carries an idempotency key (safe to retry writes).

## Clauses

### inject-bounded-policy

### retry-transient-only

### decorator-over-port

### backoff-waits-on-context

### idempotency-key-writes

### test-retry-paths

---
family: retry-backoff
languages: [go]
---

# Retry and backoff family

## Applies to

Reference tools: a backoff helper package.

## Clauses

### inject-bounded-policy

Inject the `Policy` at bootstrap, never a global/package-level default, with `MaxAttempts` and `MaxDelay` bounded (never unbounded retries or an uncapped `MaxDelay`).

### retry-transient-only

Make `IsRetryable` false for 4xx/validation and true for transient errors, never retrying permanent errors.

### decorator-over-port

Implement retry as a decorator over the port, with the use case unaware of retry.

### backoff-waits-on-context

Wait backoff on context and honor cancellation: never `time.Sleep` for backoff, and never a busy-loop without checking `ctx.Done()`.

### idempotency-key-writes

Retry writes only with an idempotency key, never a non-idempotent write without one.

### test-retry-paths

Cover success-on-N, permanent error, exhaustion and cancellation with table-driven tests.

---
family: eventing
languages: [go]
---

# Eventing & outbox family

## Applies to

Applies to: any side effect that leaves a use-case boundary.

## Clauses

### outbox-for-side-effects

A side effect leaving the use-case boundary goes through the outbox - never an inline webhook or
HTTP/gRPC call, never a "publish later" goroutine.

- Forbidden: Publishing an event outside the transaction, or a fire-and-forget goroutine to "publish later".

- Forbidden: Calling an external webhook / another app directly from a use case or handler.

- Check: Every cross-boundary side effect goes through the outbox (no inline calls).

### insert-event-in-same-transaction

In the same transaction as the business write, insert the event. The event carries `TenantID`,
`Type` (catalog), `AggregateID`, `Payload` (JSON), `IdempotencyKey`, `OccurredAt`. Both rows
commit or neither (see [[transactions]]). The `IdempotencyKey` is **deterministic** - derived
from the event's stable identity, never random or timestamp-based.

- Check: Event inserted in the same tx as the business write; carries a deterministic `IdempotencyKey`.

- Forbidden: A random/timestamp `IdempotencyKey`, or deduping with an in-memory set that does not survive a
  restart.

### outbox-row-and-relay

The outbox row has `status`, `attempts`, `next_attempt_at`. The relay `Run(ctx)` loops on a
ticker + `ctx.Done()`, claims due pending/retryable rows, decodes each, and delivers.

- Check: Relay loop selects on `ctx.Done()` + ticker; claims due rows; marks sent/retry with backoff.

### deliver-to-sinks

Deliver fans out to every registered sink and matching webhook subscription (HMAC-signed POST),
then projects audit. On success mark sent; on failure mark retry with capped exponential backoff,
flipping to failed past the cap (see [[concurrency]], retry pattern).

### idempotent-sink

A sink implements `Handle(ctx, evt) error`, is idempotent, enriches/notifies only, and returns an
error to signal retry. Dedupe is a **DB unique-index hit** on `unique(sink, idempotency_key)`,
recorded in the **same tx** as the enrich/insert - so dedupe survives a restart; never an
in-memory `seen` set.

- Forbidden: A non-idempotent sink; swallowing a sink error to mark a row sent.

- Forbidden: A sink mutating canonical state outside its owning use case.

- Check: Sink dedupe is a DB unique index (survives restart), recorded in the sink's tx; not in-memory.

- Check: Every sink is idempotent, enrich/notify-only, returns error for retry.

### supervised-worker

The worker is supervised: `recover()` only at that boundary; one owner per goroutine; cancel on
SIGTERM.

- Check: Worker supervised; `recover()` only at the supervisor; one owner per goroutine.

### audit-projections-keyed

Audit/timeline projections are projected from the event stream as the relay processes - never
written ad-hoc. Each projection write is keyed by the deterministic `IdempotencyKey` behind a
unique index, so it is replay-safe and rebuildable. A rollup that must match a canonical write
updates in the same tx; cross-boundary projections run async off the relay.

- Forbidden: A projection that isn't replay-safe (no unique index on the key); writing audit/timeline outside
  the stream projection.

- Check: Projections are replay-safe via the key + unique index; consistency-critical rollups update in
  the canonical write's tx.

### ephemeral-fan-out-hub

For ephemeral, in-process, best-effort fan-out (live subscribers, presence/typing) use a
subscription hub (see [[observer-subscription]]): `Subscribe(ctx)` returns a handle; `Close` is
idempotent, closes the subscriber's channel exactly once, and runs on `context.AfterFunc(ctx)`, so
the stream ends promptly when its ctx ends. `Emit` MUST NEVER block on a subscriber: a full
buffer evicts the subscriber (or drops the event when only the latest value matters). No durable
delivery here. A bare `ch <- evt` inside a loop over subscribers is blocking even on a buffered
channel (the buffer fills); only a select with a `default` case or a cancel arm is allowed.

- Forbidden: Routing a durable side effect through the ephemeral bus.

- Forbidden: A subscriber held only by `weak.Pointer` when it has an end-of-life signal (a ctx, a stream, a
  `Close`); a weak ref cannot close its channel and clears only at GC.

- Forbidden: An `Emit` that blocks on a slow subscriber, or a channel closed outside the hub's lock.

- Check: Durable vs ephemeral tier chosen correctly; ephemeral subscriptions close on ctx via an idempotent Close.

### erasure-as-relay-jobs

Data erasure/DSAR runs as relay jobs, not inline; erasure records a `data.erased` event.

### declare-topic-once

Declare each event topic once, in a topics package, as a typed value that pairs its name with
 its payload type; publishers and subscribers take the topic value, so the payload type is
 checked at compile time and a bare name string never reaches `Publish` or `Subscribe`. A
 TypeScript, Python or Dart topic is the same pairing: a generic `Topic<Payload>` value.

- Forbidden: A bare topic-name string passed to `Publish` or `Subscribe`, or a topic declared more than once.

- Check: Each topic is declared once as a typed value pairing name and payload; no bare name string.

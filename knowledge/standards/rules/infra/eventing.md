---
id: eventing
name: Eventing & outbox
description: Cross-boundary side effects go through a transactional outbox; deterministic idempotency keys; idempotent sinks deduped by a DB unique index; replay-safe projections.
tags:
    - go
    - eventing
dependencies:
    - concurrency
analyzers:
    - observer-subscription
    - observer-fanout-send
---

# Eventing & outbox

> Cross-boundary side effects go through a transactional outbox: a use case persists business state
> and a domain-event row in one transaction (never inline webhooks/HTTP); a relay claims due rows and
> fans out to idempotent sinks with backoff; projections (audit, timelines) are replay-safe via a
> deterministic idempotency key + unique index.

Applies to: any side effect that leaves a use-case boundary.

{{define "when"}}
- A use case triggers a side effect outside its boundary (notification, webhook, enrichment,
  integration).
- Building a relay/worker or an idempotent sink.
- Defining a domain event or the event catalog.
- Projecting an audit trail or handling an erasure/DSAR job.
- Choosing durable outbox vs ephemeral in-process fan-out.
{{end}}

{{define "must"}}
1. A side effect leaving the use-case boundary goes through the outbox - never an inline webhook or
   HTTP/gRPC call, never a "publish later" goroutine.
2. In the same transaction as the business write, insert the event. The event carries `TenantID`,
   `Type` (catalog), `AggregateID`, `Payload` (JSON), `IdempotencyKey`, `OccurredAt`. Both rows
   commit or neither (see [[transactions]]). The `IdempotencyKey` is **deterministic** - derived
   from the event's stable identity, never random or timestamp-based.
3. The outbox row has `status`, `attempts`, `next_attempt_at`. The relay `Run(ctx)` loops on a
   ticker + `ctx.Done()`, claims due pending/retryable rows, decodes each, and delivers.
4. Deliver fans out to every registered sink and matching webhook subscription (HMAC-signed POST),
   then projects audit. On success mark sent; on failure mark retry with capped exponential backoff,
   flipping to failed past the cap (see [[concurrency]], retry pattern).
5. A sink implements `Handle(ctx, evt) error`, is idempotent, enriches/notifies only, and returns an
   error to signal retry. Dedupe is a **DB unique-index hit** on `unique(sink, idempotency_key)`,
   recorded in the **same tx** as the enrich/insert - so dedupe survives a restart; never an
   in-memory `seen` set.
6. The worker is supervised: `recover()` only at that boundary; one owner per goroutine; cancel on
   SIGTERM.
7. Audit/timeline projections are projected from the event stream as the relay processes - never
   written ad-hoc. Each projection write is keyed by the deterministic `IdempotencyKey` behind a
   unique index, so it is replay-safe and rebuildable. A rollup that must match a canonical write
   updates in the same tx; cross-boundary projections run async off the relay.
8. For ephemeral, in-process, best-effort fan-out (live subscribers, presence/typing) use a
   subscription hub (see [[observer-subscription]]): `Subscribe(ctx)` returns a handle; `Close` is
   idempotent, closes the subscriber's channel exactly once, and runs on `context.AfterFunc(ctx)`, so
   the stream ends promptly when its ctx ends. `Emit` MUST NEVER block on a subscriber: a full
   buffer evicts the subscriber (or drops the event when only the latest value matters). No durable
   delivery here. A bare `ch <- evt` inside a loop over subscribers is blocking even on a buffered
   channel (the buffer fills); only a select with a `default` case or a cancel arm is allowed.
9. Data erasure/DSAR runs as relay jobs, not inline; erasure records a `data.erased` event.
10. Declare each event topic once, in a topics package, as a typed value that pairs its name with
    its payload type; publishers and subscribers take the topic value, so the payload type is
    checked at compile time and a bare name string never reaches `Publish` or `Subscribe`. A
    TypeScript, Python or Dart topic is the same pairing: a generic `Topic<Payload>` value.
{{end}}

{{define "examples"}}
Clauses 1 and 2 - the event is inserted in the same transaction as the write, with a deterministic
idempotency key.

Bad:

```go
func (usecase Create) Execute(ctx context.Context, input Input) error {
	if err := usecase.repo.Insert(ctx, input); err != nil {
		return err
	}
	go usecase.webhook.Post(input)
	return nil
}
```

Good:

```go
type thingCreated struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func (usecase Create) Execute(ctx context.Context, input Input) (err error) {
	tx, err := usecase.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() { err = finish(tx, err) }()
	if err = usecase.repo.InsertTx(ctx, tx, input); err != nil {
		return fmt.Errorf("insert thing: %w", err)
	}
	payload, err := json.Marshal(thingCreated{ID: input.ID, Name: input.Name})
	if err != nil {
		return fmt.Errorf("encode payload: %w", err)
	}
	event := outbox.Event{
		TenantID:       input.TenantID,
		Type:           "thing.created",
		AggregateID:    input.ID,
		Payload:        payload,
		IdempotencyKey: "thing.created:" + input.ID,
		OccurredAt:     input.OccurredAt,
	}
	if err = usecase.outbox.InsertTx(ctx, tx, event); err != nil {
		return fmt.Errorf("insert outbox event: %w", err)
	}
	return nil
}
```

Clause 10 - the topic carries its payload type, so a mismatched payload does not compile.

Bad:

```go
func publishCreated(ctx context.Context, bus Bus, thing Thing) error {
	return bus.Publish(ctx, "thing.created", thing)
}
```

Good:

```go
type Topic[Payload any] struct{ name string }

func NewTopic[Payload any](name string) Topic[Payload] { return Topic[Payload]{name: name} }

func ThingCreated() Topic[Thing] { return NewTopic[Thing]("thing.created") }

func ThingDeleted() Topic[ThingID] { return NewTopic[ThingID]("thing.deleted") }

func Publish[Payload any](
	ctx context.Context,
	bus Bus,
	topic Topic[Payload],
	payload Payload,
) error {
	return bus.Send(ctx, topic.name, payload)
}
```

```ts
export type Topic<Payload> = Readonly<{ name: string; payload?: Payload }>;

export const thingCreated = (): Topic<Thing> => ({ name: "thing.created" });

export function publish<Payload>(bus: Bus, topic: Topic<Payload>, payload: Payload): void {
  bus.send(topic.name, payload);
}
```

```python
Payload = TypeVar("Payload")


@dataclasses.dataclass(frozen=True)
class Topic(Generic[Payload]):
    name: str


def thing_created() -> Topic[Thing]:
    return Topic[Thing]("thing.created")


def publish(bus: Bus, topic: Topic[Payload], payload: Payload) -> None:
    bus.send(topic.name, payload)
```

```dart
final class Topic<Payload> {
  const Topic(this.name);
  final String name;
}

const thingCreated = Topic<Thing>('thing.created');

void publish<Payload>(Bus bus, Topic<Payload> topic, Payload payload) =>
    bus.send(topic.name, payload);
```
{{end}}

{{define "forbidden"}}
- Publishing an event outside the transaction, or a fire-and-forget goroutine to "publish later".
- Calling an external webhook / another app directly from a use case or handler.
- A non-idempotent sink; swallowing a sink error to mark a row sent.
- A random/timestamp `IdempotencyKey`, or deduping with an in-memory set that does not survive a
  restart.
- A projection that isn't replay-safe (no unique index on the key); writing audit/timeline outside
  the stream projection.
- A sink mutating canonical state outside its owning use case.
- Routing a durable side effect through the ephemeral bus.
- A subscriber held only by `weak.Pointer` when it has an end-of-life signal (a ctx, a stream, a
  `Close`); a weak ref cannot close its channel and clears only at GC.
- An `Emit` that blocks on a slow subscriber, or a channel closed outside the hub's lock.
- A bare topic-name string passed to `Publish` or `Subscribe`, or a topic declared more than once.
{{end}}

{{define "validation"}}
- [ ] Every cross-boundary side effect goes through the outbox (no inline calls).
- [ ] Event inserted in the same tx as the business write; carries a deterministic `IdempotencyKey`.
- [ ] Sink dedupe is a DB unique index (survives restart), recorded in the sink's tx; not in-memory.
- [ ] Projections are replay-safe via the key + unique index; consistency-critical rollups update in
  the canonical write's tx.
- [ ] Relay loop selects on `ctx.Done()` + ticker; claims due rows; marks sent/retry with backoff.
- [ ] Every sink is idempotent, enrich/notify-only, returns error for retry.
- [ ] Worker supervised; `recover()` only at the supervisor; one owner per goroutine.
- [ ] Durable vs ephemeral tier chosen correctly; ephemeral subscriptions close on ctx via an idempotent Close.
- [ ] Each topic is declared once as a typed value pairing name and payload; no bare name string.
{{end}}

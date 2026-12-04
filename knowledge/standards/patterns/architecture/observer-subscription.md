---
id: observer-subscription
name: Observer with a subscription handle
description: Every subscriber gets a handle whose idempotent Close is tied to its ctx by context.AfterFunc; the hub holds open subscriptions strongly, never blocks Emit and closes each channel once under its lock; weak.Pointer is only a leak guard behind the same handle.
tags:
    - go
    - concurrency
dependencies:
    - concurrency
---

# Observer with a subscription handle

> Every subscriber gets a handle. `Close` is idempotent and is tied to the subscriber's ctx by
> `context.AfterFunc`. The hub holds open subscriptions strongly. `Emit` never blocks. The channel
> closes exactly once, under the hub's lock. `weak.Pointer` is only a leak guard behind the same
> handle: it answers who keeps whom alive, never when the subscription ends.

Reference tools: Go 1.24+ `weak` and `runtime.AddCleanup`, `context.AfterFunc`.

{{define "when"}}
- An in-process observer/registry where subscribers come and go (live streams, presence, typing).
- Ephemeral fan-out where the stream must end promptly when the subscriber's ctx ends.
{{end}}

{{define "must"}}
1. `Subscribe` MUST return a handle with an idempotent `Close`; a subscriber with a ctx MUST be tied
   to it by `context.AfterFunc(ctx, sub.Close)`, and a manual `Close` MUST release that registration
   (call the stop func).
2. The hub MUST close a subscriber's channel exactly once, under the same lock `Emit` sends under,
   so a send can NEVER race a close.
3. `Emit` MUST NEVER block: on a full buffer it evicts the subscriber (default: the stream ends and
   the client resyncs) or, where only the latest value matters, drops the event; the choice is
   stated in a comment beside the eviction branch.
4. A callback observer MUST be called outside the hub's lock (snapshot, unlock, call), so `OnEvent`
   may call `Close`.
5. `weak.Pointer` is allowed only for an observer with no end-of-life signal that the subject must
   not keep alive; it still returns the same handle, pairs with `runtime.AddCleanup` calling
   `Close`, and the hub MUST tolerate delivery to the observer until the next GC.
{{end}}

{{define "recipe"}}
The stream handler: the stream ctx ends the subscription, which closes `Events` and ends the loop.

```go
func Watch[Event any](hub *Hub[Event], stream eventStream[Event]) error {
	sub := hub.Subscribe(stream.Context())
	defer sub.Close()
	for event := range sub.Events() {
		if err := stream.Send(event); err != nil {
			return err
		}
	}
	return stream.Context().Err()
}
```

The weak guard, only for an observer with no end-of-life signal: store `weak.Make(target)` in the
same kind of handle and register `runtime.AddCleanup(target, func(h *Handle) { h.Close() }, handle)`.
The cleanup arg MUST NOT reach `target`, or `target` is never collected and the cleanup never runs.
`Emit` snapshots the live targets under the lock and calls `OnEvent` outside it.
{{end}}

{{define "examples"}}
Bad: the weak hub. Nothing can close the channel, and the entry clears only at GC, or never while a
reader uses the subscriber.

```go
type weakSubscriber[Event any] struct{ events chan Event }

type weakHub[Event any] struct {
	mu   sync.Mutex
	subs []weak.Pointer[weakSubscriber[Event]]
}

func (hub *weakHub[Event]) Subscribe(sub *weakSubscriber[Event]) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	hub.subs = append(hub.subs, weak.Make(sub))
}
```

Good: the subscription handle, closed on ctx, with a non-blocking `Emit`.

```go
type Hub[Event any] struct {
	mu     sync.Mutex
	subs   map[*Subscription[Event]]struct{}
	buffer int
}

type Subscription[Event any] struct {
	hub    *Hub[Event]
	events chan Event
	stop   func() bool
	closed bool
}

func (hub *Hub[Event]) Subscribe(ctx context.Context) *Subscription[Event] {
	sub := &Subscription[Event]{hub: hub, events: make(chan Event, hub.buffer)}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	// AfterFunc never runs Close synchronously, so registering under the lock cannot deadlock.
	sub.stop = context.AfterFunc(ctx, sub.Close)
	hub.subs[sub] = struct{}{}
	return sub
}

func (sub *Subscription[Event]) Events() <-chan Event { return sub.events }

func (sub *Subscription[Event]) Close() {
	sub.hub.mu.Lock()
	defer sub.hub.mu.Unlock()
	sub.closeLocked()
}

func (sub *Subscription[Event]) closeLocked() {
	if sub.closed {
		return
	}
	sub.closed = true
	sub.stop()
	delete(sub.hub.subs, sub)
	close(sub.events)
}

func (hub *Hub[Event]) Emit(event Event) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for sub := range hub.subs {
		select {
		case sub.events <- event:
		default:
			sub.closeLocked() // slow subscriber: evict, the stream ends, the client resyncs
		}
	}
}
```
{{end}}

{{define "forbidden"}}
- A subscriber held only by `weak.Pointer` when it has a ctx, a stream or a `Close`.
- A strong-reference subscriber list with no `Close` (leak).
- A blocking `Emit`; a channel closed by the reader or outside the hub's lock; a non-idempotent
  `Close`.
- Storing the ctx on the subscription (store only the `AfterFunc` stop func).
- An `AddCleanup` arg that reaches the observer (it then never runs).
{{end}}

{{define "validation"}}
- [ ] `Subscribe(ctx)` returns a handle; `Close` is idempotent and runs on `context.AfterFunc(ctx)`.
- [ ] The channel closes once, under the lock `Emit` sends under; `Emit` never blocks.
- [ ] A slow subscriber is evicted by default; drop only where the latest value alone matters.
- [ ] `weak.Pointer`, if present, sits behind the same handle with an `AddCleanup` calling `Close`.
{{end}}

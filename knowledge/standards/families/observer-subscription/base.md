---
family: observer-subscription
languages: [go]
---

# Observer with a subscription handle family

## Applies to

Reference tools: Go 1.24+ `weak` and `runtime.AddCleanup`, `context.AfterFunc`.

## Clauses

### subscription-handle

`Subscribe` MUST return a handle with an idempotent `Close`; a subscriber with a ctx MUST be tied
to it by `context.AfterFunc(ctx, sub.Close)`, and a manual `Close` MUST release that registration
(call the stop func).

- Forbidden: A strong-reference subscriber list with no `Close` (leak).
- Forbidden: Storing the ctx on the subscription (store only the `AfterFunc` stop func).

### close-once-under-lock

The hub MUST close a subscriber's channel exactly once, under the same lock `Emit` sends under,
so a send can NEVER race a close.

### emit-never-blocks

`Emit` MUST NEVER block: on a full buffer it evicts the subscriber (default: the stream ends and
the client resyncs) or, where only the latest value matters, drops the event; the choice is
stated in a comment beside the eviction branch.

### callback-outside-lock

A callback observer MUST be called outside the hub's lock (snapshot, unlock, call), so `OnEvent`
may call `Close`.

### weak-leak-guard-only

`weak.Pointer` is allowed only for an observer with no end-of-life signal that the subject must
not keep alive; it still returns the same handle, pairs with `runtime.AddCleanup` calling
`Close`, and the hub MUST tolerate delivery to the observer until the next GC.

- Forbidden: An `AddCleanup` arg that reaches the observer (it then never runs).

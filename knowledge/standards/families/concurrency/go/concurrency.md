---
id: concurrency
target: rules/domain/concurrency.md
name: Concurrency
description: Goroutine ownership and context discipline; errgroup/WaitGroup over hand-rolled channels; worker loops on ctx.Done(); -race never silenced.
tags:
    - go
    - concurrency
linters:
    - noctx
    - govet
analyzers:
    - golangci-lint
    - time-discipline
    - context-discipline
---

# Concurrency

> Every goroutine has one owner; `context.Context` is the first param and never stored on a struct;
> `errgroup`/`WaitGroup` over hand-rolled channels; worker loops select on `ctx.Done()`; the race
> detector is never silenced.

## Words

- scope: any concurrent Go code
- rule: concurrency
- unit: goroutine
- ends: stops
- owners: a `WaitGroup`, an `errgroup`, a result channel or a supervisor
- unowned: `go f()` with no owner or stop tracking
- cancel_param: `ctx context.Context`
- cancel_name: a `Context`
- no_store: a struct field
- cancel_check: takes `ctx` first and forwards it
- token: context
- root: `context.Background()`
- timeout: `context.WithTimeout` or `WithCancel`
- release: always `defer cancel()`
- release_bad: a `WithCancel` or `WithTimeout` with no `defer cancel()`
- fanout: `errgroup.WithContext(ctx)` and `g.Go(func() error {...})`
- fanout_short: `errgroup` or `WaitGroup`
- loop: runs `for { select { case <-ctx.Done(): return ctx.Err(); case <-ticker.C: ... } }`
- pace: a `time.Ticker`
- bad_pace: `time.Sleep`
- clock_test: an interface, under `testing/synctest`
- exit: `<-ctx.Done()`
- pace_short: a ticker
- marker_where: on or directly above the `for`
- queue: channel
- sender: sender
- queue_default: unbuffered channels
- guard: an embedded unexported `sync.Mutex`
- catch: `recover()`
- transport: transport panic-recovery middleware or interceptor (see [[rest-adapter]], [[grpc]])
- transport_short: transport panic-recovery middleware or interceptor
- race_tool: `go test -race ./...`
- race_bad: Silencing the race detector; shipping any `-race` finding
- race_short: `-race`
- cancel_cap: a `map[key]context.CancelFunc` (store the `CancelFunc`, NEVER the `ctx`)
- signal: a buffered-by-one channel with `select { case ch <- struct{}{}: default: }`
- pool: worker pool (see [[dispatch-pool]])
- bg: a context derived with `context.WithoutCancel(ctx)`, never `context.Background()` (it loses trace values) and never the live request `ctx` (cancelled with the request)
- bg_short: `context.WithoutCancel(ctx)`, not `context.Background()` or the live request `ctx`
- key_form: an unexported type (`type ctxKey struct{}` or an unexported named type)
- key_bad: a bare `string` or `int`
- limiter: `errgroup.SetLimit(n)`
- unbounded: an uncapped `g.Go` loop
- cleanup: `context.AfterFunc(ctx, cleanup)`
- waiter: goroutine
- cause: cancel with a cause (`context.WithCancelCause(ctx)` plus `cancel(err)`, or `WithTimeoutCause` or `WithDeadlineCause`)
- cause_read: `context.Cause(ctx)`
- plain: Plain `WithCancel` or `WithTimeout`

## Applies to

## When

- Spawning a goroutine or fanning out work.
- Working with channels, `sync.Mutex`, or `sync.WaitGroup`.
- Designing a long-running worker/relay loop.
- Propagating or honoring context cancellation/timeouts.
- Starting owned background work that must outlive the request that triggered it.
- Defining or reading a context value key.
- Bounding fan-out concurrency with no per-key ordering requirement.

## Clauses

### owner

### cancel-param

### propagate

Fact: Never treat `ctx.Err()` or `context.Canceled` as success or log it and continue; return it.
Forbidden: Swallowing `context.Canceled`.
Check: The inbound context is propagated and every `WithCancel` or `WithTimeout` is paired with `defer cancel()`. A fresh `context.Background()` is `context-discipline/fresh-root`, ctx not first is `context-discipline/position`.

### fan-out

### worker-loop

Forbidden: `select{}` to block forever instead of returning from main.

### process-lifetime

Fact: `time.Tick` is permitted in exactly this case.
Go 1.23 made an unreferenced ticker collectable, which removes the GC leak but not the goroutine leak.
Forbidden: A `time.Tick` loop, or any ticker loop, with no `<-ctx.Done()` arm and no `pulsarules:process-lifetime` marker.
Check: Any ticker loop with no `<-ctx.Done()` arm carries the marker and a reason.

### queue-ownership

Fact: Read with the two-value form `val, ok := <-ch`.
Check: Every channel has a documented ender and receives use the two-value form.

### shared-state

Fact: Use `sync.RWMutex` only when reads vastly outnumber writes.

### supervisor-recover

Check: `recover()` appears only at a worker-supervisor boundary or transport panic-recovery middleware or interceptor.

### race-proof

### outlive-cancel

Forbidden: Storing a `ctx`, on a struct or in a map, to cancel later.
Check: Work that outlives its request is cancelled via a stored `CancelFunc`, never a stored `ctx`.

### hand-off

### outlive-ctx

Forbidden: `context.Background()` or the live request `ctx` for owned background work that outlives its request.

### context-key

Check: Context value keys are an unexported type.

### bounded-fanout

Fact: Reach for [[dispatch-pool]] only when work must stay ordered per key or needs a durable backlog.
Check: Bounded fan-out with no per-key ordering uses `errgroup.SetLimit(n)`; ordered or durable fan-out uses the keyed pool.

### cancel-cleanup

Fact: `AfterFunc` returns a `stop` function that unregisters it and reports whether it had fired.
Forbidden: A goroutine whose only job is to wait on `ctx.Done()` and then clean up.
Check: Cancellation cleanup uses `context.AfterFunc`, not a dedicated goroutine.

### cancel-cause

Fact: `ctx.Err()` collapses every reason into `Canceled` or `DeadlineExceeded`, too coarse to wrap into a domain error (see [[errors]]).
Forbidden: Reporting a cancellation reason through `ctx.Err()` where a caller must tell the causes apart.
Check: Where the reason matters, cancellation carries a cause read via `context.Cause(ctx)`.

### timer-owner

Fact: Whoever creates a timer or ticker stops it: `defer ticker.Stop()` in the owning goroutine.

### effect-cleanup

N/A: Go has no `$effect`; a started goroutine is owned under [[concurrency#owner]].

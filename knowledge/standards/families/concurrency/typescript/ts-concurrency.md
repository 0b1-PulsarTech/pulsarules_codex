---
id: ts-concurrency
target: rules/domain/ts-concurrency.md
name: Concurrency - TypeScript and Svelte
go_counterpart: concurrency
description: Async ownership and cancellation discipline for TypeScript, JavaScript and Svelte - no floating promise, an AbortSignal first parameter on every blocking function, bounded fan-out, and every timer, interval and listener cleared by the object that started it.
tags:
    - typescript
    - concurrency
---

# Concurrency - TypeScript and Svelte

> Every promise has one owner that awaits it; an `AbortSignal` is the first parameter of every
> blocking function and is never stored on an object; fan-out is bounded and cancels on the first
> failure; every timer, interval and listener is cleared by the object that started it.

## Words

- scope: any asynchronous TypeScript, JavaScript or Svelte code
- rule: ts-concurrency
- unit: promise
- ends: settles
- owners: the caller awaits it, returns it, or hands it to `Promise.all` or `Promise.allSettled`
- unowned: A floating promise: an async call whose result is neither awaited, returned nor `void`-marked with a reason and a `.catch`
- cancel_param: `signal: AbortSignal`
- cancel_name: an `AbortSignal`
- no_store: a class field
- cancel_check: takes `signal` first and forwards it
- token: signal
- root: `AbortController`
- timeout: `AbortSignal.timeout(ms)` (combine signals with `AbortSignal.any([...])`)
- release: clear a deadline timer in `finally`
- release_bad: a deadline timer not cleared in `finally`
- fanout_short: `Promise.all` and aborts the siblings on the first failure
- loop: loops `while (!signal.aborted)`
- pace: an awaited timer from the injected `Clock`, itself cancelled by the signal
- bad_pace: a busy loop or an `await sleep` that ignores the signal
- clock_test: [[ts-testing]]
- exit: `signal.aborted`
- pace_short: the injected `Clock`
- marker_where: on or directly above it
- queue: queue
- sender: producer
- queue_default: a bounded queue
- guard: a promise chain per key or a small mutex object
- catch: An unhandled-rejection or uncaught-exception handler
- transport: the process entry point (`process.on("unhandledRejection")`)
- transport_short: the process entry point
- cancel_cap: a `Map<key, AbortController>` held by the worker, never the request's signal
- signal: a single pending flag the consumer clears
- pool: worker pool
- bg_short: its own `AbortController`, not the request signal
- key_form: a private `AsyncLocalStorage` declared in the module that owns the value, exposed through its get and run functions
- key_bad: a string key into a shared `Map`
- limiter: a limiter of n concurrent tasks
- unbounded: an unbounded `Promise.all`
- cleanup: `signal.addEventListener("abort", cleanup, { once: true })`
- waiter: promise
- cause: abort with a reason (`controller.abort(reason)`)
- cause_read: `signal.reason`
- plain: A plain `controller.abort()`

## Applies to

Fact: The TypeScript analogue of [[concurrency]]: a promise is the goroutine's counterpart, an `AbortSignal` the `context.Context`'s.

## When

- Calling an async function, starting a promise or fanning out work.
- Starting a `setTimeout`, `setInterval`, `requestAnimationFrame`, event listener or subscription.
- Writing a Svelte `$effect`, `onMount` or action that touches the outside world.
- Designing a long-running worker, poller or relay loop.
- Propagating or honoring cancellation and timeouts.
- Starting background work that must outlive the request that triggered it.

## Clauses

### owner

Fact: A deliberate fire-and-forget is `void task()` with a reason beside it and its own `.catch` converting the failure to a result (see [[ts-errors]]).
Lint with `@typescript-eslint/no-floating-promises`.
Check: Every fire-and-forget is `void` with a reason and a `.catch`.

### cancel-param

Fact: Pass it to `fetch` and every API that accepts one.

### propagate

### fan-out

Override: Fan out with `Promise.all`; on the first failure abort the shared controller so the siblings stop, then await the rest.
Use `Promise.allSettled` only where every outcome is wanted.
A failure inside the fan-out is returned as a result, not rejected.
Why: A promise has no group that cancels its siblings, so the abort is explicit.

### worker-loop

### process-lifetime

### queue-ownership

Override: A queue is bounded, and its sole producer closes it on abort so consumers drain the in-flight items.
Why: A TypeScript queue is a library object, so the producer's close is the ender.

### shared-state

Override: State shared across an `await` is not protected by the single thread: a read, an `await` and a write interleave with other callers.
Serialise per key through a promise chain or a small mutex object, held for the smallest scope, never calling a user callback.
Why: The event loop makes the read-await-write the race, so the guard is per key.
Forbidden: A read-await-write on shared state with no per-key serialisation.

### supervisor-recover

### race-proof

N/A: The event loop runs one callback at a time, so no `-race` detector exists; `await` interleaving is [[ts-concurrency#shared-state]] and the proof is [[ts-testing]].

### outlive-cancel

Override: Work that must outlive its request owns its `AbortController`, held in a `Map<key, AbortController>` by the worker, never one derived from the live request signal, which aborts with the request.
Why: A signal carries no values to keep, so one rule covers the cancel capability and its source.
Check: Background work owns its controller and does not derive it from the request signal. An unchained controller is `context-discipline/fresh-root`; a late AbortSignal is `context-discipline/position`.

### hand-off

Override: Hand work off without blocking the producer through a bounded queue or a coalescing wake (a pending flag the consumer clears).
For ordered work use one promise chain per key, bounded and cancelled by an `AbortSignal`.
Why: A promise chain is the keyed pool of a single-threaded runtime.

### outlive-ctx

See: [[ts-concurrency#outlive-cancel]]

### context-key

### bounded-fanout

### cancel-cleanup

### cancel-cause

### timer-owner

Forbidden: A timer or listener handle nothing clears.
Fact: Keep the handle from `setTimeout`, `setInterval`, `requestAnimationFrame` or a subscription, and clear it in `dispose()`, `finally` or cleanup.
Every `addEventListener` has a `removeEventListener`, or uses `{ signal }` or `{ once: true }`.
Check: Every timer, interval, frame and subscription handle is cleared by its owner; every `addEventListener` has a removal, `{ signal }` or `{ once: true }`.

### effect-cleanup

Fact: Svelte `$effect`, `onMount` and actions are the usual case: a timer left running fires against torn-down state.

---
id: dart-concurrency
target: rules/domain/dart-concurrency.md
name: Concurrency - Dart
go_counterpart: concurrency
description: Future, Stream and isolate ownership with cancellation discipline for Dart - no unawaited Future, a caller-owned cancel token first on every blocking function, bounded fan-out, and every Timer, StreamSubscription and Isolate cancelled by the object that started it.
tags:
    - dart
    - concurrency
---

# Concurrency - Dart

> Every `Future` has one owner that awaits it; a cancel token is the first parameter of every
> blocking function and is never stored on an object; fan-out is bounded and cancels on the first
> failure; every `Timer`, `StreamSubscription` and `Isolate` is ended by the object that started it.

## Words

- scope: any asynchronous Dart code
- rule: dart-concurrency
- unit: future
- ends: completes
- owners: the caller awaits it, returns it, or hands it to `Future.wait`
- unowned: An unawaited `Future`: an async call whose result is neither awaited, returned nor wrapped in `unawaited(...)` with a reason and its own error handling
- cancel_param: `CancelToken token` (a caller-owned class, or a `CancelableOperation` from `package:async`)
- cancel_name: a `CancelToken`
- no_store: a field
- cancel_check: takes `token` first and forwards it
- token: token
- root: `CancelToken()`
- timeout: `Future.timeout(limit)`
- release: cancel the token when the limit fires
- release_bad: a `Future.timeout` that leaves the work running
- fanout_short: `Future.wait` over a bounded batch and cancels the token on the first failure
- loop: loops `while (!token.isCancelled)`
- pace: an awaited `Future.delayed` or a `Timer.periodic` the token stops
- bad_pace: a busy loop or a `Future.delayed` the token never stops
- clock_test: `fakeAsync`, see [[dart-testing]]
- exit: `token.isCancelled`
- pace_short: a `Future.delayed` or `Timer.periodic` the token stops
- marker_where: on or directly above it
- catch: A `runZonedGuarded` handler or a broad `catch (error)`
- transport: the process entry point (`runZonedGuarded` in `main`)
- transport_short: the process entry point
- key_form: a private `Object()` declared in the library that owns the value, exposed through its get and run functions around `runZoned(zoneValues: ...)`
- key_bad: a string key into a shared `Map`
- limiter: `Pool(n)` from `package:pool` and `pool.withResource`
- unbounded: an unbounded `Future.wait(items.map(...))`
- cleanup: `CancelableOperation.fromFuture(work, onCancel: cleanup)`
- waiter: `Future`
- cause: cancel with a reason (`token.cancel(reason)`)
- cause_read: `token.reason`
- plain: A plain `token.cancel()`

## Applies to

Fact: The Dart analogue of [[concurrency]]: a `Future` is the goroutine's counterpart.
Dart has no `AbortSignal` and a `Future` cannot be cancelled, so cancellation is cooperative through a passed token, and a callee that ignores it is not cancellable.

## When

- Calling an async function, starting a `Future` or fanning out work.
- Starting a `Timer`, `Timer.periodic`, a `Stream.listen` or an `Isolate`.
- Designing a long-running worker, poller or relay loop.
- Propagating or honoring cancellation and timeouts.
- Starting background work that must outlive the call that triggered it.

## Clauses

### owner

Fact: A deliberate fire-and-forget is `unawaited(task())` with a reason beside it and its own error handling converting the failure to a result (see [[dart-errors]]).
Lint with `unawaited_futures`.
An `Isolate` has the same single owner: it ends through `Isolate.exit`, or the owner closes its `ReceivePort` and calls `Isolate.kill`.

### cancel-param

### propagate

Fact: Never treat a cancelled token as success or log it and continue; return the cancelled error of [[dart-errors]].
Forbidden: Swallowing a cancellation.

### fan-out

Override: Fan out with `Future.wait`; on the first failure cancel the shared token so the siblings stop, then await the rest.
Why: `Future.wait` has no group that cancels its siblings, so the cancel is explicit.

### worker-loop

### process-lifetime

### queue-ownership

Override: A `StreamController` is bounded through `onPause` and `onResume`, and its sole producer calls `close()` so consumers drain the in-flight events.
Why: A `StreamController` is a library object, so the producer's close is the ender.

### shared-state

Override: State shared across an `await` is not protected by the single isolate thread: a read, an `await` and a write interleave with other callers.
Serialise per key through a `Future` chain, held for the smallest scope, never calling a user callback.
Why: The event loop makes the read-await-write the race, so the guard is per key.
Forbidden: A read-await-write on shared state with no per-key serialisation.

### supervisor-recover

### race-proof

N/A: Isolates share no memory and one `Isolate` runs one callback at a time, so no `-race` detector exists; `await` interleaving is [[dart-concurrency#shared-state]] and the proof is [[dart-testing]].

### outlive-cancel

Override: Work that must outlive its call owns its `CancelToken`, held in a `Map<key, CancelToken>` by the worker, never the token of the live call.
Why: A token carries no values to keep, so one rule covers the cancel capability and its source.
Check: Background work owns its token and does not derive it from the caller's.

### hand-off

Override: Hand work off without blocking the producer through a bounded `StreamController` or a coalescing wake (a pending flag the consumer clears).
For ordered work use one `Future` chain per key, cancelled by the token.
Why: A `Future` chain is the keyed pool of a single-threaded event loop.

### outlive-ctx

See: [[dart-concurrency#outlive-cancel]]

### context-key

### bounded-fanout

### cancel-cleanup

### cancel-cause

### timer-owner

Forbidden: A `Timer` or `StreamSubscription` its owner never cancels.
Fact: Keep the handle from `Timer`, `Timer.periodic` or `Stream.listen`, and cancel it in `dispose()`, `close()` or a `finally`.

### effect-cleanup

N/A: Dart has no reactive `$effect`; the handle a started effect keeps is cancelled under [[dart-concurrency#timer-owner]].

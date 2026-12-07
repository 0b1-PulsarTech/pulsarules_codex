---
id: ts-concurrency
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

Applies to: any asynchronous TypeScript, JavaScript or Svelte code. The TypeScript analogue of
[[concurrency]]: a promise is the goroutine's counterpart, an `AbortSignal` the `context.Context`'s.
Go's channel, `sync.Mutex`, `recover()` pairing and `-race` clauses are not restated as written,
because the event loop runs one callback at a time; their reading is below (clause 8 for the lock,
clause 9 for `recover`, [[ts-testing]] for the proof). Dart states the same ownership in
[[dart-style#await-owned]].

{{define "when"}}
- Calling an async function, starting a promise or fanning out work.
- Starting a `setTimeout`, `setInterval`, `requestAnimationFrame`, event listener or subscription.
- Writing a Svelte `$effect`, `onMount` or action that touches the outside world.
- Designing a long-running worker, poller or relay loop.
- Propagating or honoring cancellation and timeouts.
- Starting background work that must outlive the request that triggered it.
{{end}}

{{define "must"}}
1. Every promise has exactly one owner that knows when it settles: the caller awaits it, returns
   it, or hands it to `Promise.all` or `Promise.allSettled`. No floating promise. A deliberate
   fire-and-forget is `void task()` with a reason beside it and its own `.catch` converting the
   failure to a result (see [[ts-errors]]), because a rejection nobody awaits is an unhandled
   rejection that can end the process. Lint with `@typescript-eslint/no-floating-promises` and
   `no-misused-promises`.
2. Make `signal: AbortSignal` the first parameter of every blocking or I/O function, and pass it
   to `fetch` and every API that accepts one. Never store an `AbortSignal` on a class field.
3. Propagate the inbound signal; never start a fresh root `AbortController` inside a request
   handler. Bound a call with `AbortSignal.timeout(ms)` and combine signals with
   `AbortSignal.any([...])`. A timer started to enforce a deadline is cleared in `finally`.
4. Fan out with `Promise.all`; on the first failure abort the shared controller so the siblings
   stop, then await the rest. Use `Promise.allSettled` only where every outcome is wanted. A
   failure inside the fan-out is returned as a result, not rejected.
5. A long-running worker loops `while (!signal.aborted)` and paces itself by awaiting a timer
   through the injected `Clock`, never a busy loop and never an unbounded `await sleep` that
   ignores the signal; the sleep is itself cancelled by the signal. A `setInterval` with no owner
   to clear it is a leak: the sole exception is a loop that lives and dies with the process, which
   carries a comment naming that reason (`pulsarules:process-lifetime <reason>`), the marker
   [[concurrency]] clause 5 uses for Go's `time.Tick`.
6. Every timer and listener has an owner that clears it. The handle returned by `setTimeout`,
   `setInterval`, `requestAnimationFrame` or a subscription is stored by the object that started
   it, and `clearTimeout`, `clearInterval`, `cancelAnimationFrame` or `unsubscribe` runs in its
   `dispose()`, `finally` or cleanup function. Every `addEventListener` has a matching
   `removeEventListener`, or is registered with `{ signal }` or `{ once: true }`, so the listener
   dies with its owner.
7. A Svelte `$effect`, `onMount` or action that starts a timer, a listener, a subscription or a
   `fetch` returns the cleanup function that clears it: the effect re-runs or the component
   unmounts, and a timer left running keeps firing against torn-down state. `$effect` is only for
   the outside world, so an effect without a cleanup for what it started is a leak.
8. State shared across an `await` is not protected by the single thread: a read, an `await` and a
   write on the same value interleave with other callers, the event-loop form of a data race.
   Serialise per key through one promise chain or a small mutex object, hold it for the smallest
   scope, and never call a user callback while holding it.
9. An unhandled-rejection or uncaught-exception handler is sanctioned at exactly two boundaries:
   a worker supervisor that restarts its loop, and the process entry point
   (`process.on("unhandledRejection")`, the transport's error middleware). Anywhere else it hides
   a bug; see [[errors]]'s `recover()` rule.
10. Work that must outlive its request owns its own `AbortController`, held in a
    `Map<key, AbortController>` by the worker; keep the controller, the cancel capability, never
    the request's signal, and never derive the worker's controller from the live request signal,
    which aborts when the request ends and takes the background work with it.
11. Register cancellation-triggered cleanup with
    `signal.addEventListener("abort", cleanup, { once: true })`, never a promise that only awaits
    the signal and then cleans up. When a caller must tell why work ended, abort with a reason,
    `controller.abort(reason)`, and read `signal.reason`.
12. Hand work off without blocking the producer through a bounded queue: a full queue drops or
    persists, never grows an unbounded array, and the sole producer closes it on abort so
    consumers drain in-flight items. Cap simple fan-out with a limiter of n tasks.
{{end}}

{{define "examples"}}
Clause 1 - no floating promise; the owner awaits, or converts the failure.

Bad:

```ts
export function save(order: Order): void {
  store.write(order);
  audit.record(order);
}
```

Good:

```ts
export async function save(signal: AbortSignal, order: Order): Promise<SaveError | null> {
  const [, writeError] = await store.write(signal, order);
  if (writeError !== null) {
    return writeError;
  }
  void audit.record(order).catch(() => undefined);
  return null;
}
```

Clauses 3 and 6 - a deadline whose timer and listener are cleared by their owner.

Bad:

```ts
export function watch(target: EventTarget, onTick: () => void): void {
  setInterval(onTick, 1000);
  target.addEventListener("change", onTick);
}
```

Good:

```ts
export class Watcher {
  private readonly timer: ReturnType<typeof setInterval>;

  constructor(
    private readonly target: EventTarget,
    private readonly onTick: () => void,
  ) {
    this.timer = setInterval(onTick, 1000);
    target.addEventListener("change", onTick);
  }

  dispose(): void {
    clearInterval(this.timer);
    this.target.removeEventListener("change", this.onTick);
  }
}
```

Clause 7 - a Svelte effect returns the cleanup for what it started.

Bad:

```ts
$effect(() => {
  setInterval(() => refresh(), 5000);
  window.addEventListener("resize", measure);
});
```

Good:

```ts
$effect(() => {
  const timer = setInterval(() => refresh(), 5000);
  window.addEventListener("resize", measure);
  return () => {
    clearInterval(timer);
    window.removeEventListener("resize", measure);
  };
});
```
{{end}}

{{define "forbidden"}}
- A floating promise: an async call whose result is neither awaited, returned nor `void`-marked
  with a reason and a `.catch`.
- A blocking function with no `AbortSignal`; an `AbortSignal` stored on an object; a fresh root
  `AbortController` inside a request handler.
- A `setTimeout`, `setInterval` or `requestAnimationFrame` handle nothing clears; an
  `addEventListener` with no removal, `{ signal }` or `{ once: true }`.
- A Svelte `$effect`, `onMount` or action that starts a timer, listener, subscription or fetch and
  returns no cleanup.
- A busy loop or an `await sleep` that ignores the signal; a worker loop with no `signal.aborted`
  exit.
- A read-await-write on shared state with no per-key serialisation.
- A blanket unhandled-rejection handler outside a supervisor or the process entry point.
- Background work derived from the live request signal; an unbounded queue or unbounded fan-out.
{{end}}

{{define "validation"}}
- [ ] No floating promise; every fire-and-forget is `void` with a reason and a `.catch`.
- [ ] Every blocking function takes `signal` first and forwards it; no stored signal.
- [ ] Fan-out is bounded and aborts the siblings on the first failure.
- [ ] Every timer, interval, animation frame and subscription handle is cleared by its owner.
- [ ] Every `addEventListener` has a removal, a `{ signal }` or `{ once: true }`.
- [ ] Every Svelte `$effect`, `onMount` and action that starts something returns its cleanup.
- [ ] Shared state across an `await` is serialised per key.
- [ ] Background work owns its controller and does not derive it from the request signal.
{{end}}

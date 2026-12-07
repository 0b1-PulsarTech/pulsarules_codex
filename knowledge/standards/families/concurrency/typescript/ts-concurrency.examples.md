{{clauses "owner"}} - no floating promise; the owner awaits, or converts the failure.

Bad:

```ts
export function save(order: Order): void {
  store.write(order);
}
```

Good:

```ts
export async function save(signal: AbortSignal, order: Order): Promise<SaveError | null> {
  const [, writeError] = await store.write(signal, order);
  return writeError;
}
```

{{clauses "timer-owner"}} - a timer and a listener cleared by their owner.

Bad:

```ts
export function watch(target: EventTarget, onTick: () => void): void {
  setInterval(onTick, 1000);
  target.addEventListener("change", onTick);
}
```

Good:

```ts
export function watch(target: EventTarget, onTick: () => void): () => void {
  const timer = setInterval(onTick, 1000);
  target.addEventListener("change", onTick);
  return () => {
    clearInterval(timer);
    target.removeEventListener("change", onTick);
  };
}
```

{{clauses "effect-cleanup"}} - a Svelte effect returns the cleanup for what it started.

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

{{clauses "hand-off"}} - per-key order on a bounded, cancellable chain.

Bad:

```ts
export function runAll(jobs: Job[]): Promise<void[]> {
  return Promise.all(jobs.map((job) => job.run()));
}
```

Good:

```ts
export class KeyedChain {
  private readonly tails = new Map<string, Promise<void>>();

  run(key: string, signal: AbortSignal, job: (signal: AbortSignal) => Promise<void>): Promise<void> {
    const tail = (this.tails.get(key) ?? Promise.resolve()).then(() => job(signal));
    const next = tail.catch(() => undefined);
    this.tails.set(key, next);
    void next.then(() => this.tails.get(key) === next && this.tails.delete(key));
    return tail;
  }
}
```

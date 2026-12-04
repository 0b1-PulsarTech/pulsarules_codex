---
id: ts-concurrency
name: TypeScript concurrency
---

TypeScript concurrency governs promise ownership and cancellation in TypeScript, JavaScript and
Svelte: no floating promise, an `AbortSignal` first parameter on every blocking function, bounded
fan-out, and every timer, interval and listener cleared by the object that started it (a Svelte
`$effect` returns its cleanup). Reach for it whenever you call or start async work, start a timer or
listener, write a Svelte effect, or design a worker loop. It is the TypeScript analogue of this
repo's `concurrency`; the proof of shutdown lives in `ts-testing`.

The rules below are the composed ts-concurrency rule.

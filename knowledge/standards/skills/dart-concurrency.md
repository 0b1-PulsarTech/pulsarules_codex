---
id: dart-concurrency
name: Dart concurrency
---

Dart concurrency governs `Future`, `Stream` and isolate ownership: no unawaited `Future`, a
caller-owned cancel token first on every blocking function, bounded fan-out, and every `Timer`,
`StreamSubscription` and `Isolate` ended by the object that started it. Reach for it whenever you
call async work, start a timer or a listener, spawn an isolate, or write a worker loop. It is the
Dart analogue of this repo's `concurrency`; the fake-time proof lives in `dart-testing`.

The rules below are the composed dart-concurrency rule.

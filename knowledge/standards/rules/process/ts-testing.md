---
id: ts-testing
name: TypeScript testing
go_counterpart: testing
description: Colocated foo.test.ts beside foo.ts, table-driven cases named testCases and testCase covering success and every failure kind, fake timers instead of a sleep or a clock field, whole-value assertions, real-database repository tests, and proof that shutdown releases timers and listeners.
tags:
    - typescript
    - testing
analyzers:
    - missing-test-mirror
---

# TypeScript testing

> One `foo.test.ts` beside each `foo.ts`; table-driven cases named `testCases` and `testCase`
> covering the success path and every failure kind; fake timers, never a real wait or a clock
> field added to seam time; one whole-value assertion; real-database repository tests; proof that a
> shutdown releases every timer and listener.

Applies to: every `.test.ts` and `.test.js` file, and a Svelte component test, in a TypeScript,
JavaScript or Svelte project. The TypeScript analogue of [[testing]]; the shared colocation clause
is [[testing]] clause 15. Go's `-race` detector, `testing/synctest` bubble and
`httptest.NewTestServer` clauses are not restated: the event loop has no data race to detect, and
fake timers are the bubble's counterpart.

{{define "when"}}
- Writing a unit test for a TypeScript or JavaScript function, class or module.
- Adding a source file that has no test beside it.
- Testing a function that can fail with more than one error kind.
- Testing expiry, backoff, debounce, a timer or a retry.
- Writing a repository or end-to-end test.
{{end}}

{{define "must"}}
1. One `foo.test.ts` beside each `foo.ts`, named for it; a Svelte component test is `Card.test.ts`
   beside `Card.svelte`; never a separate `tests/` or `__tests__/` tree. A test reaches the unit
   through its exports: an ES module exposes nothing else, so there is no unexported helper to
   reach and no black-box variant to avoid. Never export a symbol only so a test can see it.
2. A unit test does no I/O: no network, disk, database or real wait. Depend on a small interface
   and pass a fake. Hand-write a fake only up to 2 methods; past 2 use a typed mock of the
   interface from the project's mock library (`mock<Store>()`), never a multi-method fake copied
   into each test file. A shared fixture builder lives in one test-helper module imported by the
   tests that need it.
3. Default to a table-driven shape. The collection is `testCases` and the row variable is
   `testCase`, NEVER `tt`, `tests` or `cases`; a row has `name`, `input`, `want` and `wantError`,
   and `name` is the test title, so a failing row is identifiable by name alone. Name locals
   descriptively, never `i`, `n` or `e`.
4. Cover the success path and every failure path a unit can produce. A function that returns one
   of several error kinds (see [[ts-errors]]) gets at least one row per kind, asserted on the
   returned `error` whole, never one "returns some error" assertion that would pass for the wrong
   kind. `toThrow` is for a broken-invariant throw only.
5. Run independent tests concurrently (`test.concurrent`, `describe.concurrent`) where they share
   no state; a test that shares state is isolated, not serialised by a global.
6. Deterministic time: code under test never reads the wall clock or sleeps just so a test can
   pass, and you NEVER add a `now: () => Date` field only to seam time in a test. Drive expiry,
   backoff, debounce, ticks and timeouts with fake timers (`vi.useFakeTimers()`,
   `vi.advanceTimersByTime(ms)`, `vi.setSystemTime(at)`), restoring real timers in `afterEach`;
   the analyzer flags a `() => Date` field as it flags `now func() time.Time` in Go. In a browser
   E2E suite (puppeteer, playwright) the clock that matters is the page's, which `vi.useFakeTimers`
   never reaches: control it with `page.clock` or `evaluateOnNewDocument` fake timers, or CDP
   `Emulation.setVirtualTimePolicy`. A test that pins the clock imports its pinning module
   first, before any module that reads the clock at load.
7. Never sleep to wait for readiness or for an effect: await the promise or advance the fake
   timers. Every test isolates its own state; every timer, server and listener a test starts is
   released in `afterEach`.
8. Repository tests are real-database round-trips from a test factory, kept in a separate
   `foo.integration.test.ts` beside the source and selected by their own test project; never a SQL
   mock. `globalSetup` builds the factory once and each test gets a fresh database. End-to-end
   tests live in their own project and boot the real server through one engine factory that
   returns only when ready.
9. A concurrency or at-most-once test needs a release barrier or it is vacuous. Gate every task on
   one shared `start` promise, release them together with its resolver, then assert the
   observable invariant (exactly one winner, no double effect). Without the barrier the tasks can
   run in sequence and pass against broken code.
10. A module that owns a timer, a listener, a worker or a pool proves its shutdown: after
    `dispose()` the fake timer count is zero (`vi.getTimerCount()`) and no listener remains.
11. Assert a result whole: one `expect(got).toStrictEqual(want)` against a complete `want`, never a
    chain of field checks that skips the fields nobody listed. A test function and its helpers
    carry no comment beyond a directive (`test-comment`); the title is the documentation.
{{end}}

{{define "examples"}}
Clauses 3, 4 and 11 - a table with one row per error kind, asserted whole.

```ts
import { describe, expect, test } from "vitest";
import { parsePrice } from "./price";

describe("parsePrice", () => {
  const testCases = [
    { name: "valid", input: '{"cents":5}', want: [5, null] },
    { name: "bad json", input: "{", want: [null, { kind: "invalid_json" }] },
    { name: "bad shape", input: "{}", want: [null, { kind: "invalid_shape" }] },
  ] as const;

  for (const testCase of testCases) {
    test(testCase.name, () => {
      expect(parsePrice(testCase.input)).toStrictEqual(testCase.want);
    });
  }
});
```

Clause 6 - fake timers instead of a real wait.

Bad:

```ts
test("expires", async () => {
  const cache = new Cache({ ttlMs: 1000 });
  cache.put("k", "v");
  await new Promise((resolve) => setTimeout(resolve, 2000));
  expect(cache.get("k")[0]).toBeNull();
  expect(cache.get("k")[1]).not.toBeNull();
});
```

Good:

```ts
import { afterEach, beforeEach, expect, test, vi } from "vitest";
import { Cache } from "./cache";

beforeEach(() => vi.useFakeTimers());
afterEach(() => vi.useRealTimers());

test("expires", () => {
  const cache = new Cache({ ttlMs: 1000 });
  cache.put("k", "v");
  vi.advanceTimersByTime(2000);
  expect(cache.get("k")).toStrictEqual([null, { kind: "expired" }]);
});
```

Clause 9 - a release barrier so the tasks genuinely contend.

```ts
import { expect, test } from "vitest";
import { Claims } from "./claims";

test("exactly one claim wins", async () => {
  const claims = new Claims();
  let release!: () => void;
  const start = new Promise<void>((resolve) => (release = resolve));
  const attempts = Array.from({ length: 8 }, async () => {
    await start;
    return claims.take("slot");
  });
  release();
  const winners = (await Promise.all(attempts)).filter((won) => won);
  expect(winners).toHaveLength(1);
});
```
{{end}}

{{define "forbidden"}}
- A test under a separate `tests/` or `__tests__/` tree, or a source file with no test beside it.
- Naming the table or its row `tt`, `tests` or `cases`; bare loop-index locals.
- A single "returns some error" assertion standing in for coverage of several error kinds.
- A `now: () => Date` field added just to seam time; a real `setTimeout` wait or `sleep` in a test.
- A SQL mock or an in-memory database faker; real external systems with no isolation.
- A multi-method fake copied into each test file instead of a typed mock.
- A race or at-most-once test with no `start` release barrier.
- A module that owns timers or listeners with no test proving its shutdown releases them.
- A chain of field assertions where one whole-value `expect` says it; a comment inside a test.
- A clock-pinning import placed after a module that reads the clock at load.
{{end}}

{{define "validation"}}
- [ ] Each source file has a `foo.test.ts` beside it; no separate test tree.
- [ ] Unit tests do no I/O; a fake has at most 2 methods, a larger one is a typed mock.
- [ ] Tables use `testCases` and `testCase`, never `tt` or `tests`; every error kind has a row.
- [ ] Time is driven by fake timers (the page clock in a browser suite); no real wait; the clock pin imports first.
- [ ] Repository tests use a real database in their own project; no SQL mock.
- [ ] Concurrency tests gate every task on a shared `start` promise.
- [ ] An owner of timers or listeners has a test proving its shutdown.
- [ ] Results are asserted whole; tests carry no comments.
{{end}}

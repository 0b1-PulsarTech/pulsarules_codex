---
id: ts-testing
target: rules/process/ts-testing.md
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

> One `foo.test.ts` beside each `foo.ts`; table-driven `testCases`/`testCase` covering every failure kind;
> fake timers, never a real wait or a clock field; one whole-value assertion; real-database
> repository tests; proof that shutdown releases every timer and listener.

## Words

- scope: every `.test.ts` and `.test.js` file, and a Svelte component test, in a TypeScript, JavaScript or Svelte project
- pair: `foo.test.ts` beside `foo.ts`; a Svelte component test is `Card.test.ts`
- port: a small interface
- mock: use a typed mock (`mock<Store>()`) from the project mock library
- mock_noun: a typed mock
- unit: file
- helper: one test-helper module
- cases: testCases
- case: testCase
- bad_names: `tt`, `tests` or `cases`
- row: a row has `name`, `input`, `want` and `wantError`
- title: the test title
- group: `describe`
- group_ex: `describe("parsePrice", ...)`
- errors: ts-errors
- how: whole
- raise_assert: `toThrow`
- raise_noun: throw
- parallel: concurrently (`test.concurrent`, `describe.concurrent`)
- clock_field: `now: () => Date` field
- fake_clock: fake timers (`vi.useFakeTimers()`, `vi.advanceTimersByTime(ms)`, `vi.setSystemTime(at)`), restoring real timers in `afterEach`
- sleep: `setTimeout` wait or `sleep`
- clock_short: fake timers (the page clock in a browser suite)
- await: await the promise or advance the fake timers
- release: `afterEach` releases each timer, server and listener
- db_gate: kept in `foo.integration.test.ts` beside the source, in its own test project
- db_setup: `globalSetup` builds the factory once and each test gets a fresh database.
- db_check: in their own project
- e2e_each: They live in their own test project; each test gets a fresh database.
- task: task
- barrier: one shared `start` promise (its resolver releases them)
- owner: module
- owns: a timer, a listener, a worker or a pool
- proof: after `dispose()` the fake timer count (`vi.getTimerCount()`) is zero and no listener remains
- whole: one `expect(got).toStrictEqual(want)`
- doc: the title
- runner: `vitest run`
- grpc_inmem: `createRouterTransport`
- bubble_bad: a real socket opened under fake timers
- bubble_good: run on `MockAgent` under fake timers
- volatile: `id` and `updatedAt`
- post_avoid: `toMatchObject` or an `expect.any` placeholder

## Applies to

Fact: The TypeScript analogue of [[testing]]. `-race` and `testing/synctest` have no counterpart: the event loop has no data race to detect, and fake timers are the bubble's counterpart.

## When

- Writing a unit test for a TypeScript or JavaScript function, class or module.
- Testing an error kind or a timer.

## Clauses

### colocated

Fact: A test reaches the unit through its exports; never export a symbol only so a test can see it.
Forbidden: A test under a separate `tests/` or `__tests__/` tree.

### fakes

### shared-fixture

### table-driven

### group-names

### every-failure

### raise-assert

### parallel

### fake-time

Fact: In a browser E2E suite (puppeteer, playwright) the clock that matters is the page's, which `vi.useFakeTimers` never reaches: control it with `page.clock` or `evaluateOnNewDocument` fake timers, or CDP `Emulation.setVirtualTimePolicy`.
A test that pins the clock imports its pinning module first, before any module that reads the clock at load.
Forbidden: A clock-pinning import placed after a module that reads the clock at load.
Check: The clock pin imports first.

### injected-clock

N/A: `vi.setSystemTime(at)` pins the `Date` global, so no clock object is injected.

### no-sleep-wait

### real-db

### e2e-engine

### e2e-post-state

### e2e-case

### grpc-bufconn

Override: A gRPC end-to-end test calls the router through `createRouterTransport` from `@connectrpc/connect`, never a port.
Why: In-memory transport, the counterpart of `bufconn`.
Forbidden: A gRPC test on a real port.

### fixture-builders

Override: Build a fixture with an immutable chainable builder: `withX()` returns a new builder, `build()` returns the value, absence is a named method such as `withoutExpiration()`.
Never a giant literal or an `undefined` argument.
Why: Spreading `readonly` fields is inline construction.
Forbidden: A giant fixture literal; `undefined` for absence.

### race-barrier

### shutdown-proof

### bubble-http-server

Override: An HTTP round-trip test uses `undici`'s `MockAgent` with `disableNetConnect()` under `vi.useFakeTimers()`.
Why: No socket opens, so the fake clock drives every timeout.

### bubble-sleep

N/A: `synctest.Sleep` is a Go bubble call; `vi.advanceTimersByTime(ms)` is its counterpart here.

### whole-compare

### no-test-comments

### no-ui-framework

N/A: `package:flutter_test` is a Dart widget-test package; a Svelte component test uses the same runner as any other test.

### run-suite

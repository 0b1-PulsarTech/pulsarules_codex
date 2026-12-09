---
id: dart-testing
target: rules/process/dart-testing.md
name: Dart testing
go_counterpart: testing
description: One _test.dart per source file, colocated by mirroring the lib/src path; table-driven cases named testCases/testCase (never tt); package:test, never package:flutter_test; cover the success path and every DomainError variant a unit can produce.
tags:
    - dart
    - testing
references:
    - dart-test-package
analyzers:
    - missing-test-mirror
enforced_by:
    "colocated": [missing-test-mirror]
---

# Dart testing

> One `_test.dart` per source file, colocated by mirroring the `lib/src` path under `test/`;
> table-driven cases named `testCases`/`testCase` (never `tt`); `package:test`, never
> `package:flutter_test`; cover the success path and every failure path a unit can produce.

## Words

- scope: every `_test.dart` file in a project where Dart is the authorial language
- pair: `lib/src/<path>/<name>.dart` is tested by `test/<path>/<name>_test.dart` (`dart test` requires `test/`; `src/` is dropped)
- port: a small `abstract interface class`
- mock: generate the mock (`package:mockito` with `@GenerateNiceMocks`) into `<name>_test.mocks.dart`
- mock_noun: a generated mock
- unit: file
- helper: one helper file under `test/`
- cases: testCases
- case: testCase
- bad_names: `tt`, `tests` or `cases`
- row: a row is a record (`(name: ..., input: ..., want: ...)`) or a small local class
- title: the `test()` description
- group: `group()`
- group_ex: `Type.method` for a single method
- errors: dart-errors
- how: whole (`expect(result.error, isA<Variant>())`, or equality with the sealed value; [[dart-style#closed-variants]])
- raise_assert: `throwsA`
- raise_noun: throw
- parallel: in parallel (`dart test` runs files concurrently)
- clock_field: `DateTime Function() now` field
- fake_clock: `package:fake_async`'s `fakeAsync`
- sleep: `Future.delayed` or `Timer` wait
- clock_short: `fakeAsync`
- clock: `clock.now()` from `package:clock`
- direct: `DateTime.now()`
- clock_check: `clock.now()`
- await: await the `Future` or elapse the `fakeAsync` clock
- release: `addTearDown`
- db_gate: tagged `integration`
- db_setup: `setUpAll` builds the factory once; `setUp` gives each test a fresh database.
- db_check: behind a tag
- e2e_each: They carry an `e2e` tag; `setUpAll` builds the engine and each test gets a fresh database.
- task: task
- barrier: one shared `Completer<void>` (completing it releases them)
- owner: class
- owns: a `Timer` or a `StreamSubscription`
- proof: after `dispose()` the `fakeAsync` clock has no pending timer and no subscription is live
- whole: one `expect(got, equals(want))`
- doc: the `test()` description
- runner: `dart test` (via the project's `task check` or `task toolchain:check` entrypoint)
- grpc_inmem: in-memory streams
- bubble_bad: a real socket under `fakeAsync`
- bubble_good: run in memory under `fakeAsync`
- volatile: `id` and `updatedAt`
- post_avoid: an `isA<T>().having(...)` chain

## Applies to

Fact: The Dart analogue of [[testing]] and [[integration-tests]]. `-race` and `testing/synctest` have no counterpart: an isolate shares no memory, and `fakeAsync` is the bubble's counterpart.

## When

- Writing a unit test for a Dart function, class, or use case.
- Testing a failure variant.

## Clauses

### colocated

### fakes

### shared-fixture

### table-driven

### group-names

Forbidden: A `test()` description that is a coded id.

### every-failure

### raise-assert

### parallel

### fake-time

### injected-clock

### no-sleep-wait

### real-db

### e2e-engine

### e2e-post-state

### e2e-case

### grpc-bufconn

Override: A gRPC end-to-end test serves a `ConnectionServer` over `package:http2` `viaStreams` connections joined by `StreamController`s, never a port.
Why: Paired streams are the in-memory transport, the counterpart of `bufconn`.
Forbidden: A gRPC test on a real port.

### fixture-builders

Override: Build a fixture with an immutable chainable builder: a `final` class whose `withX()` returns a new builder, `build()` returns the value, absence is a named method such as `withoutExpiration()`.
Never a giant literal or a `null` argument.
Why: A `const` value built inline outgrows reading.
Forbidden: A giant literal; `null` for absence.

### race-barrier

### shutdown-proof

### bubble-http-server

Override: An HTTP round-trip test calls a `shelf` `Handler`, or a `MockClient` from `package:http/testing`, inside `fakeAsync`.
Why: No socket opens, so the fake clock drives every timeout.

### bubble-sleep

N/A: `synctest.Sleep` is a Go bubble call; `async.elapse(duration)` is its counterpart here.

### whole-compare

### no-test-comments

### no-ui-framework

### run-suite

Fact: A change to a `sealed` hierarchy or its exhaustive `switch` re-verifies every switch site the compiler flags.
Check: `dart test` passes before the change is reported done.

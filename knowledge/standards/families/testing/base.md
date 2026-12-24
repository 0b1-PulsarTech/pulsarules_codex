---
family: testing
languages: [go, typescript, python, dart]
---

# Testing family

## Applies to

Applies to: {{.scope}}.

## Clauses

### colocated

One test file per source file, named for it: {{.pair}}.

- Forbidden: A source file with no test file.
- Check: Each source file has its test file.

### fakes

A unit test does no I/O: no network, disk, database or real wait.
Depend on {{.port}} and pass a fake.
Hand-write a fake only up to 2 methods; past 2, {{.mock}}, never a multi-method fake copied into each test {{.unit}}.

- Forbidden: Real I/O, or a real external system with no isolation, in a unit test.
- Check: Unit tests do no I/O; a fake has at most 2 methods, a larger one is {{.mock_noun}}.

### shared-fixture

Put a shared fixture builder or fake in {{.helper}}, imported by the tests that need it.

### table-driven

Table-driven by default.
The collection is `{{.cases}}` and the row variable is `{{.case}}`, NEVER {{.bad_names}}; {{.row}}.
A row's `name` is {{.title}}, so a failing row is identifiable by name alone.
Name locals descriptively, never `i`, `n` or `e`.

- Forbidden: Naming the table or its row {{.bad_names}}; bare loop-index locals.
- Check: Tables use `{{.cases}}` and `{{.case}}`, never {{.bad_names}}.

### group-names

Name the outer {{.group}} after the symbol under test ({{.group_ex}}); title each test as a scenario phrase, never a coded id.

### every-failure

Cover the success path and every failure path a unit can produce.
A function that returns one of several error kinds (see [[{{.errors}}]]) gets at least one row per kind, asserted on the returned error {{.how}}, never one "returns some error" assertion that would pass for the wrong kind.

- Forbidden: One "returns some error" assertion standing in for several error kinds.

### raise-assert

{{.raise_assert}} is for a broken-invariant {{.raise_noun}} only.

### parallel

Run independent tests {{.parallel}} where they share no state; a test that shares state is isolated, not serialised by a global.

### fake-time

Deterministic time: code under test never reads the wall clock or sleeps just so a test can pass, and you NEVER add a {{.clock_field}} only to seam time in a test.
Drive expiry, backoff, debounce, ticks and timeouts with {{.fake_clock}}.
A fake server's simulated latency is behavior, not a test wait: write it inside the function that answers the request.

- Forbidden: A {{.clock_field}} added just to seam time; a real {{.sleep}} in a test.
- Check: Time is driven by {{.clock_short}}; no real wait.

### injected-clock

Domain, use-case and worker code that needs richer time takes {{.clock}}, never {{.direct}} called directly.

- Forbidden: Reading the clock directly ({{.direct}}) in domain or worker code.
- Check: Time-reading code uses {{.clock_check}}.

### no-sleep-wait

Never sleep to wait for readiness or for an effect: {{.await}}.
Every test isolates its own state and releases what it starts ({{.release}}).

### real-db

Repository tests are real-database round-trips from a test factory, {{.db_gate}}, never a SQL mock.
{{.db_setup}}

- Forbidden: A SQL mock or any in-memory database faker.
- Check: Repository tests use a real-database factory {{.db_check}}; no SQL mock.

### e2e-engine

End-to-end tests boot the real server through one engine factory that returns only when ready.
{{.e2e_each}}

### e2e-post-state

Assert the persisted post-state of an end-to-end test with one typed matcher per entity.
The matcher zeroes the volatile fields ({{.volatile}}) on a copy of both values, then compares the whole value, never field by field and never {{.post_avoid}}.

- Forbidden: A field-by-field post-state assertion, or {{.post_avoid}}.
- Check: Each entity has one typed matcher that zeroes its volatile fields and compares the whole value.

### e2e-case

Declare an end-to-end case as a value of three parts: the seed, the runner that drives the request, and the post-state matchers.
Each part is reusable across cases, so a new case composes existing parts instead of adding a new test body.

- Forbidden: A case written as one body that seeds, calls and asserts inline.
- Check: A case is a declarative value of seed, runner and matchers.

### grpc-bufconn

A gRPC end-to-end test boots the gRPC server on a `bufconn` listener alongside HTTP; share auth via a shared runner context.

- Check: gRPC end-to-end tests run on {{.grpc_inmem}}.

### fixture-builders

Use immutable, chainable fixture builders and composed fixture sets.
A builder states absence with a named method, never with a zero argument, and a chain of `with` calls ends in the call that builds the value.

- Forbidden: A zero, empty or null argument standing in for an absent value.
- Check: Fixtures come from immutable builders; absence is a named method.

### race-barrier

A concurrency or at-most-once test needs a release barrier or it is vacuous: without one the tasks can run serially and pass against broken code.
Gate every {{.task}} on {{.barrier}}, release them together, then assert the invariant (exactly one winner, no double effect).

- Forbidden: A race or at-most-once test with no release barrier.
- Check: Concurrency tests gate every {{.task}} on a shared barrier.

### shutdown-proof

A {{.owner}} that owns {{.owns}} MUST prove its shutdown: {{.proof}}.

- Forbidden: A {{.owner}} that owns {{.owns}} with no shutdown test.
- Check: An owner of {{.owns}} has a test proving its shutdown.

### bubble-http-server

An HTTP round-trip test inside a `synctest.Test` bubble builds its server with `httptest.NewTestServer(t, handler)` (Go 1.27), never `httptest.NewServer` or `NewTLSServer`.
`NewTestServer` serves over an in-memory network the bubble can see; the older constructors bind a real loopback socket the bubble does not count as durably blocked, so the fake clock never advances and the test deadlocks.
Use it for handler-level round-trips; keep the booted-server harness of [[testing#e2e-engine]] where real wiring is under test.

- Forbidden: {{.bubble_bad}}.
- Check: HTTP round-trips {{.bubble_good}}.

### bubble-sleep

Inside a bubble, sleep with `synctest.Sleep(delay)`, not `time.Sleep(delay)` followed by `synctest.Wait()`; `Sleep` is exactly that pair, and the hand-written version races on whether the system under test has settled.

- Forbidden: A hand-written `time.Sleep(delay)` plus `synctest.Wait()` pair where `synctest.Sleep(delay)` says it.
- Check: In-bubble sleeps use `synctest.Sleep`.

### whole-compare

Assert a comparable result with {{.whole}} against a complete `want`, never a chain of field checks: the chain skips the fields nobody listed.

- Forbidden: A chain of field assertions where one whole-value assertion says it.
- Check: A result is asserted whole against a complete `want`.

### no-test-comments

A test function and its helpers carry no comment beyond a directive (`test-comment`); {{.doc}} is the documentation.

- Forbidden: A comment inside a test.
- Check: Tests carry no comments.

### no-ui-framework

Depend on `package:test`, never `package:flutter_test`; a project with no Flutter widget tree has nothing for `flutter_test` to pump or find.

- Forbidden: `package:flutter_test` in a project with no Flutter target.
- Check: Tests depend on `package:test`, not `package:flutter_test`.

### run-suite

Run {{.runner}} before reporting a change done.

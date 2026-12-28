---
family: instrumentation-port
languages: [any]
---

# Instrumentation port family

## Applies to

Applies to: a client, driver, worker or library that reports what it did - a metric, a span, a
duration event - without knowing who listens. Spans opened inside a use case stay in [[observability]].

## Clauses

### call-the-port-always

The code always calls the port and never asks whether one was given: no nil, null or None check
and no optional call around it (`port-nil-guard`).

- Forbidden: A check for an absent monitor around an instrumentation call.
- Check: Every instrumentation call is unconditional (`port-nil-guard`).

### stub-by-default

The constructor installs a stub that does nothing. The option or argument that sets the port
ignores an absent value and keeps the stub, so passing nil never breaks the first call. The real
implementation is chosen only where the process starts.

- Forbidden: A stub the caller must remember to pass.
- Check: Building the client with no port, and with an absent one, runs an operation without failing.

### emitter-declares-port

The code that emits declares the port, and keeps it small: one method for success, one for failure.
Add a start method only when a listener must correlate a start with its end.

- Forbidden: A new port method for each new operation.
- Check: The port lives beside its emitter and has two methods, three at most.

### typed-event

Each call carries one typed event: the operation, the duration, the counts and, on failure, the error.

- Forbidden: A free map of attributes in the event.
- Check: The event is a named type with named fields.

### closed-operation-names

The operation name is a typed constant from a closed list, with no id and no variable value in it.

- Forbidden: An operation name built from data.
- Check: Every operation name is a declared constant.

### no-payload-in-event

The event never carries a payload, personal data or a secret; it carries counts and sizes
(see [[logging#never-log-secrets]]).

- Forbidden: A request, a response or a row inside an event.
- Check: Event fields are the operation, numbers, a duration and the error.

### one-event-per-operation

Every operation ends in exactly one event, on every path out: success, each failure, cancellation.

- Forbidden: A return path that emits nothing, or emits twice.
- Check: A test covers each path and compares the full list of events.

### port-cannot-fail-the-work

The port returns nothing, does not block and does not change the result of the operation. An
implementation that can raise or throw is contained in the adapter, not at each call.

- Forbidden: An operation that fails or waits because its monitor did.
- Check: No port method returns an error, and a slow sink hands work to a queue.

### call-outside-locks

Never call the port while holding a lock; an implementation accepts concurrent calls
(`port-call-under-lock`, Go only).

- Forbidden: An instrumentation call inside a critical section.
- Check: The port contract is exercised by concurrent callers.

### sdk-only-in-adapter

A metrics, tracing or logging SDK is imported only by the adapter that implements the port, and
that adapter is built at startup and injected, never a global and never registered on import
(`sdk-outside-adapter` checks the import, not the global).

- Forbidden: A global monitor.
- Check: Only the adapter package imports the SDK (`sdk-outside-adapter`).

### fan-out-isolates-sinks

Several destinations are one implementation of the same port that calls each of them and isolates
a failure, so one broken sink never silences the others.

- Forbidden: A list of monitors looped over in the operation itself.
- Check: A test with one failing sink still sees the event in the other.

### record-error-kind

The adapter records the kind of the error as a label, not its text; the code that handles the
error is the code that logs it (see [[logging#log-error-once]]).

- Forbidden: An error message as a metric label.
- Check: Labels hold an error kind from a closed set.

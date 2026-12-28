---
id: instrumentation-port
name: Instrumentation port
description: Code that reports metrics, spans or durations always calls a small typed port that is a do-nothing stub by default; no nil check, one typed event per operation, the SDK only in the adapter. For any language.
tags:
    - observability
    - instrumentation
analyzers:
    - port-nil-guard
    - sdk-outside-adapter
    - port-call-under-lock
enforced_by:
    "call-the-port-always": [port-nil-guard]
    "call-outside-locks": [port-call-under-lock]
    "sdk-only-in-adapter": [sdk-outside-adapter]
target: rules/infra/instrumentation-port.md
---

# Instrumentation port

> The code always calls a small typed port. The port is a stub that does nothing until startup
> injects a real one, so no caller checks for it.

## When

- Adding a monitor, a metric, a duration event or an observation hook to a client, driver, worker or library.
- Reviewing code that checks whether a monitor, tracer or reporter is set before it calls it.
- Sending one event to several destinations.

## Clauses

### call-the-port-always

### stub-by-default

### emitter-declares-port

### typed-event

### closed-operation-names

### no-payload-in-event

### one-event-per-operation

### port-cannot-fail-the-work

### call-outside-locks

### sdk-only-in-adapter

### fan-out-isolates-sinks

### record-error-kind

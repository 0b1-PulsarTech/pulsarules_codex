---
id: observability
name: Observability (tracing abstraction)
description: An injected Tracer (never global); spans with defer span.End(); errors recorded on the originating span; the concrete tracer chosen at cmd/infra with OTel confined to the adapter.
tags:
    - go
    - observability
dependencies:
    - dependency-injection
target: patterns/infra/observability.md
---

# Observability (tracing abstraction)

> An injected `Tracer` (never global); spans started in use cases with `defer span.End()`; errors
> recorded on the originating span; logs correlated via `WithSpan`; the concrete tracer (no-op,
> slog-backed basic, or OTel) chosen at cmd/infra bootstrap with OTel imports confined to the
> adapter.

## Applies to

## When

- Instrumenting a use case with tracing spans.
- Wiring the observability adapter at bootstrap.
- Correlating logs with spans.

## Clauses

### inject-tracer

### record-error-on-span

### correlate-logs

### tracer-chosen-at-bootstrap

### tracer-singleton

### unwrap-only-in-infra

### propagate-context

### low-cardinality-labels

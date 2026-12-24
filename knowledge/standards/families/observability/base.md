---
family: observability
languages: [go]
---

# Observability family

## Applies to

Reference tools: a tracer abstraction package; OpenTelemetry wired only at the infra adapter.

## Clauses

### inject-tracer

Inject the `Tracer` (never a global or package-level tracer, nor an `init()`-registered exporter); start spans in use cases with `ctx, span = uc.tracer.Start(ctx, "name", attrs)` (`var span` declared above, so `ctx` is reassigned in sight) and always `defer span.End()`.

### record-error-on-span

Record errors on the originating span (`span.RecordError(err)`; `span.SetStatus(false, "action")`) and return the wrapped error.

### correlate-logs

Correlate logs with the span: `slog.InfoContext(tracing.WithSpan(ctx, logger), "msg", ...)`.
Record an error once, not at every layer (see [[errors-logging]]).

### tracer-chosen-at-bootstrap

Choose the concrete tracer at `cmd/infra` bootstrap (`"noop"`, `"basic"` slog-backed, or `"otel"`), and confine OTel imports (`go.opentelemetry.io/*`) to the adapter: `oteladapter.NewTracer(...)` only there.

### tracer-singleton

Register the chosen tracer as a singleton; pass it through constructors.

### unwrap-only-in-infra

For OTel-only features (span links, baggage), `Unwrap()` the span in the `cmd/infra` layer only - never in domain code.

### propagate-context

Propagate context across goroutines so no span is lost.

### low-cardinality-labels

Metric labels MUST be low-cardinality: never a user ID, full URL path, or request ID as a label value - use route templates (e.g. `/users/{id}`) instead.
Rule of thumb: a label taking more than ~100 distinct values is too many.

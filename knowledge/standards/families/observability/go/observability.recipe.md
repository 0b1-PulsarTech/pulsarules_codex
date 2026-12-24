Inject the tracer; start a span; `defer span.End()`:

```go
type UseCase struct {
    repo   Repository
    tracer tracing.Tracer
}

func (uc UseCase) Create(ctx context.Context, in CreateInput) (entities.Thing, error) {
    var span tracing.Span
    ctx, span = uc.tracer.Start(ctx, "thing.Create", tracing.String("owner", in.Owner))
    defer span.End()

    created, err := uc.repo.Insert(ctx, entities.Thing{Name: in.Name, Owner: in.Owner})
    if err != nil {
        span.RecordError(err)
        span.SetStatus(false, "insert thing")
        return entities.Thing{}, fmt.Errorf("insert thing: %w", err)
    }
    span.SetAttrs(tracing.String("thing.id", created.ID.String()))
    return created, nil
}
```

Pick the implementation at cmd/infra bootstrap:

```go
var tracer tracing.Tracer
switch conf.Tracing {
case "otel":
    tracer = oteladapter.NewTracer(exporter, resource, propagators) // OTel imports only here
case "basic":
    tracer = tracing.NewBasic(logger)
default:
    tracer = tracing.NewNoop()
}
remy.RegisterInstance(inj, tracer)
```

Correlate logs with the span:

```go
slog.InfoContext(tracing.WithSpan(ctx, logger), "thing created", slog.String("thing.id", id))
```

For OTel-only features (span links, baggage), unwrap in the cmd/infra layer only:

```go
if os, ok := span.Unwrap().(oteltrace.Span); ok {
    os.AddLink(link)
}
```

Low-cardinality metric labels - a route template, not the raw path or ID:

```go
requestsTotal.With(metric.String("route", "/users/{id}")).Inc() // not r.URL.Path or userID
```

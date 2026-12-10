The relay loop (ticker + `ctx.Done()`):

```go
func (relay *Relay) Run(ctx context.Context) error {
    ticker := relay.clock.NewTicker(relay.interval)
    defer ticker.Stop()
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C():
            if err := relay.drain(ctx); err != nil {
                relay.logger.Error("drain outbox", slog.String("error", err.Error()))
            }
        }
    }
}

func (relay *Relay) drain(ctx context.Context) error {
    rows, err := relay.outbox.ClaimDue(ctx, relay.batchSize)
    if err != nil {
        return fmt.Errorf("claim due: %w", err)
    }
    for _, row := range rows {
        relay.deliver(ctx, row)
    }
    return nil
}
```

An idempotent sink:

```go
type NotifierSink struct {
    repo   NotificationRepo
    sender Sender
}

var _ eventing.Sink[eventing.DomainEvent] = (*NotifierSink)(nil)

func (sink *NotifierSink) Handle(ctx context.Context, evt eventing.DomainEvent) error {
    // Dedupe by unique(sink, idempotency_key) in the same tx, so it survives a restart.
    return sink.repo.InsertIfNotProcessed(ctx, evt.IdempotencyKey, evt.Payload)
}
```

Supervise the worker (`recover()` only here):

```go
func Supervise(ctx context.Context, run func(context.Context) error) error {
    for {
        err := run(ctx)
        if ctx.Err() != nil {
            return ctx.Err()
        }
        var perr panicError
        if errors.As(err, &perr) {
            slog.Error("worker panicked; restarting", slog.String("error", perr.Error()))
            continue
        }
        return err
    }
}
```

Ephemeral fan-out (subscription hub) - see [[observer-subscription]] for the registry mechanics.

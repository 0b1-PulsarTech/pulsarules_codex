Clauses 1, 2 and 4 - an injected `*slog.Logger`, typed attributes, a short lowercase message.

Bad:

```go
func (relay Relay) Deliver(id string) {
	slog.Info("Delivering event.", "event_id", id)
}
```

Good:

```go
type Relay struct{ logger *slog.Logger }

func NewRelay(logger *slog.Logger) Relay { return Relay{logger: logger} }

func (relay Relay) Deliver(ctx context.Context, id string) {
	relay.logger.InfoContext(ctx, "deliver event", slog.String("event_id", id))
}
```

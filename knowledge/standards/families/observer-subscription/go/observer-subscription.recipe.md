The stream handler: the stream ctx ends the subscription, which closes `Events` and ends the loop.

```go
func Watch[Event any](hub *Hub[Event], stream eventStream[Event]) error {
	sub := hub.Subscribe(stream.Context())
	defer sub.Close()
	for event := range sub.Events() {
		if err := stream.Send(event); err != nil {
			return err
		}
	}
	return stream.Context().Err()
}
```

The weak guard, only for an observer with no end-of-life signal: store `weak.Make(target)` in the
same kind of handle and register `runtime.AddCleanup(target, func(h *Handle) { h.Close() }, handle)`.
The cleanup arg MUST NOT reach `target`, or `target` is never collected and the cleanup never runs.
`Emit` snapshots the live targets under the lock and calls `OnEvent` outside it.

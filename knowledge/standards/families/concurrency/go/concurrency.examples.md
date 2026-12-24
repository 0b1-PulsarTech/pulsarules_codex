{{clauses "owner" "cancel-param" "propagate" "fan-out" "worker-loop" "timer-owner"}} - one owner per goroutine, the inbound context first, a ticker instead of a sleep.

Bad:

```go
func Start(handler Handler) {
	go func() {
		for {
			if err := handler.Run(context.Background()); err != nil {
				slog.Warn("run failed", "err", err)
			}
			time.Sleep(time.Second)
		}
	}()
}
```

Good:

```go
func Run(ctx context.Context, handler Handler, every time.Duration) error {
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := handler.Run(ctx); err != nil {
				return fmt.Errorf("run handler: %w", err)
			}
		}
	}
}

func FanOut(ctx context.Context, jobs []Job) error {
	group, groupCtx := errgroup.WithContext(ctx)
	for _, job := range jobs {
		group.Go(func() error { return job.Do(groupCtx) })
	}
	return group.Wait()
}
```

The coalescing, non-blocking trigger - many `Notify` calls collapse to one pending wake, and `Notify`
never blocks the producer:

```go
type Notifier struct{ ch chan struct{} }

func NewNotifier() *Notifier { return &Notifier{ch: make(chan struct{}, 1)} }

func (notifier *Notifier) Notify() { // non-blocking: a wake already pending is a no-op
    select {
    case notifier.ch <- struct{}{}:
    default:
    }
}

func (notifier *Notifier) Signal() <-chan struct{} { return notifier.ch }
```

The work contract - claim a batch, process one item, name the shard key:

```go
type Handler[Work any] interface {
    Pull(ctx context.Context, limit int) ([]Work, error) // claim due items; short batch = drained
    Process(ctx context.Context, item Work) error        // transient err retried; skip returns nil
    Key(item Work) string                                // same key: one worker, in order
}
```

The pool - drain on wake or idle tick, shard with a ctx-guarded (backpressuring) send, drain in-flight
on cancel:

```go
func (pool *Pool[Work]) Run(ctx context.Context) error {
    queues := make([]chan Work, pool.workers)
    var workers sync.WaitGroup
    for shard := range queues {
        queues[shard] = make(chan Work, pool.batch) // bounded => backpressure
        queue := queues[shard]
        workers.Go(func() { for item := range queue { pool.process(ctx, item) } })
    }
    pool.loop(ctx, queues) // select: ctx.Done | trigger.Signal() | idle ticker -> drain
    for _, queue := range queues {
        close(queue) // sole sender closes; workers range-drain buffers, no send-on-closed race
    }
    workers.Wait()
    return fmt.Errorf("dispatch: run stopped: %w", ctx.Err())
}

// enqueue, called by drain for each Pull batch: the ctx-guarded send is the backpressure + cancel
// point, and the error stops drain from pulling again.
func (pool *Pool[Work]) enqueue(ctx context.Context, queues []chan Work, items []Work) error {
    for _, item := range items {
        select {
        case queues[pool.shard(pool.handler.Key(item))] <- item:
        case <-ctx.Done():
            return ctx.Err()
        }
    }
    return nil
}
```

`shard(key)` is a stable hash (`fnv32a(key) % workers`) so a key always lands on the same worker.
`process` wraps `Handler.Process` in the retry policy and a `recover()` so one poison item never kills
the worker.

Bad: the weak hub. Nothing can close the channel, and the entry clears only at GC, or never while a
reader uses the subscriber.

```go
type weakSubscriber[Event any] struct{ events chan Event }

type weakHub[Event any] struct {
	mu   sync.Mutex
	subs []weak.Pointer[weakSubscriber[Event]]
}

func (hub *weakHub[Event]) Subscribe(sub *weakSubscriber[Event]) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	hub.subs = append(hub.subs, weak.Make(sub))
}
```

Good: the subscription handle, closed on ctx, with a non-blocking `Emit`.

```go
type Hub[Event any] struct {
	mu     sync.Mutex
	subs   map[*Subscription[Event]]struct{}
	buffer int
}

type Subscription[Event any] struct {
	hub    *Hub[Event]
	events chan Event
	stop   func() bool
	closed bool
}

func (hub *Hub[Event]) Subscribe(ctx context.Context) *Subscription[Event] {
	sub := &Subscription[Event]{hub: hub, events: make(chan Event, hub.buffer)}
	hub.mu.Lock()
	defer hub.mu.Unlock()
	// AfterFunc never runs Close synchronously, so registering under the lock cannot deadlock.
	sub.stop = context.AfterFunc(ctx, sub.Close)
	hub.subs[sub] = struct{}{}
	return sub
}

func (sub *Subscription[Event]) Events() <-chan Event { return sub.events }

func (sub *Subscription[Event]) Close() {
	sub.hub.mu.Lock()
	defer sub.hub.mu.Unlock()
	sub.closeLocked()
}

func (sub *Subscription[Event]) closeLocked() {
	if sub.closed {
		return
	}
	sub.closed = true
	sub.stop()
	delete(sub.hub.subs, sub)
	close(sub.events)
}

func (hub *Hub[Event]) Emit(event Event) {
	hub.mu.Lock()
	defer hub.mu.Unlock()
	for sub := range hub.subs {
		select {
		case sub.events <- event:
		default:
			sub.closeLocked() // slow subscriber: evict, the stream ends, the client resyncs
		}
	}
}
```

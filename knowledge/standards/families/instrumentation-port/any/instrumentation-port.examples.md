{{clauses "call-the-port-always" "stub-by-default"}} - an optional monitor checked at each call becomes a stub installed by the constructor.

Bad:

```go
type Client struct{ monitor Monitor }

func (client Client) Ping(ctx context.Context) {
	if client.monitor != nil {
		client.monitor.Succeeded(ctx, Finished{Op: OpPing})
	}
}
```

Good:

```go
type Op string

const OpFetchPage Op = "fetch.page"

type Finished struct {
	Op      Op
	Elapsed time.Duration
	Rows    int
}

type Failed struct {
	Finished
	Err error
}

type Monitor interface {
	Succeeded(ctx context.Context, event Finished)
	Failed(ctx context.Context, event Failed)
}

type Discard struct{}

func (Discard) Succeeded(context.Context, Finished) {}
func (Discard) Failed(context.Context, Failed)      {}

type Option func(*Client)

func New(source Source, options ...Option) *Client {
	client := &Client{source: source, monitor: Discard{}}
	for _, option := range options {
		option(client)
	}
	return client
}

func WithMonitor(monitor Monitor) Option {
	return func(client *Client) {
		if monitor != nil {
			client.monitor = monitor
		}
	}
}
```

{{clauses "one-event-per-operation" "typed-event"}} - one event on each path out, with counts and a duration.

```go
func (client *Client) Page(ctx context.Context, number int) ([]string, error) {
	began := time.Now()
	rows, err := client.source.Page(ctx, number)
	finished := Finished{Op: OpFetchPage, Elapsed: time.Since(began), Rows: len(rows)}
	if err != nil {
		client.monitor.Failed(ctx, Failed{Finished: finished, Err: err})
		return nil, fmt.Errorf("fetch page: %w", err)
	}
	client.monitor.Succeeded(ctx, finished)
	return rows, nil
}
```

The same shape in Python, with a `Protocol`:

```python
class Monitor(Protocol):
    def succeeded(self, event: Finished) -> None: ...
    def failed(self, event: Failed) -> None: ...


class Discard:
    def succeeded(self, event: Finished) -> None:
        return None

    def failed(self, event: Failed) -> None:
        return None


class Client:
    def __init__(self, source: Source, monitor: Monitor | None = None) -> None:
        self._source = source
        self._monitor: Monitor = Discard() if monitor is None else monitor

    def ping(self) -> None:
        self._monitor.succeeded(Finished(op=Op.PING, elapsed_ms=0))
```

In TypeScript, with an interface:

```ts
export interface Monitor {
  succeeded(event: Finished): void;
  failed(event: Failed): void;
}

export class Discard implements Monitor {
  succeeded(): void {}
  failed(): void {}
}

export class Client {
  readonly #monitor: Monitor;

  constructor(monitor?: Monitor) {
    this.#monitor = monitor ?? new Discard();
  }

  ping(): void {
    this.#monitor.succeeded({ op: "ping", elapsedMs: 0 });
  }
}
```

In Dart, with an `abstract interface class`:

```dart
abstract interface class Monitor {
  void succeeded(Finished event);
  void failed(Failed event);
}

final class Discard implements Monitor {
  const Discard();

  @override
  void succeeded(Finished event) {}

  @override
  void failed(Failed event) {}
}

final class Client {
  const Client({Monitor? monitor}) : _monitor = monitor ?? const Discard();

  final Monitor _monitor;

  void ping() => _monitor.succeeded(const Finished(op: Op.ping));
}
```

{{clauses "fan-out-isolates-sinks"}} - where a sink can raise, the fan-out contains it and says why.

```python
class FanOut:
    def __init__(self, sinks: tuple[Monitor, ...], logger: Logger) -> None:
        self._sinks = sinks
        self._logger = logger

    def succeeded(self, event: Finished) -> None:
        for sink in self._sinks:
            try:
                sink.succeeded(event)
            except Exception as cause:
                self._logger.warning("sink failed", extra={"kind": type(cause).__name__})
```

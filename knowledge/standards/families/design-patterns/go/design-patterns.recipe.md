```go
type Sender interface { Send(ctx context.Context, msg Message) (Receipt, error) }

type httpSender struct{ client httpdatasource.Client }
func (sender httpSender) Send(ctx context.Context, msg Message) (Receipt, error) { /* ... */ }
var _ Sender = httpSender{}
```

```go
// Strategy + Registry: variants selected by key, no switch in the lib.
registry.Register("foo", func() Strategy { return &fooStrategy{} })
```

```go
type retrySender struct{ inner Sender; policy Policy }
func (retry retrySender) Send(ctx context.Context, msg Message) (Receipt, error) {
    return Do(ctx, retry.policy, func(ctx context.Context) (Receipt, error) {
        return retry.inner.Send(ctx, msg)
    })
}
```

A **repeated type-switch** or if-else cascade duplicated across three or more sites is the smell that
calls for Strategy + a typed Registry, not another `case` (see [[code-smells]], [[rule-engine]]).
Treat frameworks, the database, and the web as **details behind a port** chosen at the composition
root, never as the thing the domain is built on (see [[frameworks-as-plugins]]).

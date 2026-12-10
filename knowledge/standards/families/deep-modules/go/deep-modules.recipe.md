Bad, a shallow module: the interface repeats the body, one method per step, and every caller must
know the order:

```go
type Mailer interface {
    BuildHeaders(to string) map[string]string
    Render(name string, data any) (string, error)
    Dial() (net.Conn, error)
    Send(conn net.Conn, headers map[string]string, body string) error
}
```

Good, a deep module: one method and a named input, the steps hidden behind it. `render` and
`deliver` are elided; a caller that needs to swap it declares its own one-method port:

```go
type SendInput struct {
    To       string
    Template string
    Data     any
}

type SMTPSender struct{ addr string }

func (sender SMTPSender) Send(ctx context.Context, input SendInput) error {
    body, err := render(input.Template, input.Data) // render and deliver elided
    if err != nil {
        return fmt.Errorf("render %s: %w", input.Template, err)
    }
    return deliver(ctx, sender.addr, input.To, body)
}

type sender interface { // declared by the consumer, in the caller's package
    Send(ctx context.Context, input SendInput) error
}
```

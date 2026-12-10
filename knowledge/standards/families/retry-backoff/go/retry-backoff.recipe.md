```go
type retrySender struct {
    inner  Sender
    policy backoff.Policy
}

func (retry retrySender) Send(ctx context.Context, msg Message) (Receipt, error) {
    return backoff.Do(ctx, retry.policy, func(ctx context.Context) (Receipt, error) {
        return retry.inner.Send(ctx, msg)
    })
}
```

Policy built and injected at bootstrap (never a package-level default):

```go
policy := backoff.Policy{
    MaxAttempts: 5,
    BaseDelay:   200 * time.Millisecond,
    MaxDelay:    10 * time.Second,
    Jitter:      0.2,
    IsRetryable: func(err error) bool {
        var status transportStatus
        if errors.As(err, &status) {
            return status.Code == 429 || status.Code >= 500
        }
        return errors.Is(err, context.DeadlineExceeded) || isNetError(err)
    },
}
remy.RegisterInstance(inj, policy)
remy.RegisterConstructorArgs2(inj, remy.Singleton[Sender],
    func(inner Sender, retryPolicy backoff.Policy) Sender {
        return retrySender{inner, retryPolicy}
    })
```

Backoff waits on context (inside the helper):

```go
select {
case <-ctx.Done():
    return Receipt{}, ctx.Err()
case <-time.After(delay):
}
```

Test with a fake clock or microsecond `BaseDelay`: assert attempt count, permanent-error
short-circuit, exhaustion (`ErrExhausted`), and cancellation propagation.

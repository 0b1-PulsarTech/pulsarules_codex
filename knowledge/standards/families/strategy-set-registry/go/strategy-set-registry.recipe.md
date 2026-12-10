```go
type Strategy interface {
    ID() string
    Run(ctx context.Context, input Input) (Output, error)
}

var ErrUnknownStrategy = errors.New("unknown strategy")

type Set struct {
    byID map[string]Strategy
}

func NewSet(strategies ...Strategy) (Set, error) {
    byID := make(map[string]Strategy, len(strategies))
    for _, strategy := range strategies {
        if _, dup := byID[strategy.ID()]; dup {
            return Set{}, fmt.Errorf("duplicate strategy %q", strategy.ID())
        }
        byID[strategy.ID()] = strategy
    }
    return Set{byID: byID}, nil
}

func (set Set) Get(id string) (Strategy, error) {
    strategy, found := set.byID[id]
    if !found {
        return nil, fmt.Errorf("%w: %q", ErrUnknownStrategy, id)
    }
    return strategy, nil
}
```

Bootstrap is the only place that knows the codes: it reads the configured ids, constructs the matching
strategies, builds the Set and passes it to the use case.

Bad, a switch on the kind that grows with every variant:

```go
func (uc UseCase) Send(ctx context.Context, kind string, input Input) (Output, error) {
    switch kind {
    case "email":
        return sendEmail(ctx, input)
    case "sms":
        return sendSMS(ctx, input)
    }
    return Output{}, errors.New("unknown kind")
}
```

Good, a Set lookup; a new variant is one new type plus one id in bootstrap:

```go
func (uc UseCase) Send(ctx context.Context, kind string, input Input) (Output, error) {
    strategy, err := uc.strategies.Get(kind)
    if err != nil {
        return Output{}, fmt.Errorf("pick strategy: %w", err)
    }
    return strategy.Run(ctx, input)
}
```

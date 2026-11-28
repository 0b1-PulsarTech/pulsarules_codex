---
id: strategy-set-registry
name: Strategy plus Set registry
description: Variants chosen by data or configuration are a Strategy port plus a Set keyed by id, built at composition time and passed in; configuration lists the enabled ids and the only switch on a driver or mode code lives in bootstrap.
tags:
    - go
    - architecture
dependencies:
    - dependency-injection
---

# Strategy plus Set registry

> When the variant is picked by data (a provider code, a mode, a rule type), model each variant as a
> small Strategy and collect them in a Set keyed by id. The Set is built once at composition time and
> handed to its consumers; the domain looks a variant up, it never switches on a code.

This is the immutable form of the Registry in `[[design-patterns]]`: that Registry accepts
`Register` calls while the program runs, while a Set is composed once at boot and read-only after
it. Prefer the Set whenever the variants are known at startup.

Applies to: more than one interchangeable implementation selected by configuration or stored data.

{{define "when"}}
- Two or more implementations of one behavior chosen by a code, a mode or a stored type.
- A `switch` on a provider, driver or rule code is growing in the domain.
- Configuration must enable or disable variants by id.
{{end}}

{{define "recipe"}}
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
{{end}}

{{define "forbidden"}}
- A package-level `var` map of strategies, or registration from `init()`.
- A long `switch` on a driver, provider or mode code anywhere but bootstrap.
- A Set mutated after composition, or a lookup that falls back silently on an unknown id.
- Reflection or a global service locator to find a variant.
{{end}}

{{define "validation"}}
- [ ] Each variant implements one small Strategy port declared by its consumer.
- [ ] The Set is built in bootstrap, rejects duplicate ids, and is injected.
- [ ] Configuration lists the enabled ids; an unknown id is an error, not a default.
- [ ] No `switch` on a variant code outside bootstrap.
{{end}}

The lib is domain-agnostic; rules read facts only through the `Evaluator`:

```go
type Rule interface {
    Run(ctx context.Context, ev Evaluator) (bool, error)
    Decode(map[string]any) error
}

type Evaluator interface {
    Fact(key string) (any, bool)
}
```

The consuming app defines concrete rule types:

```go
type TemperatureAtLeast struct{ Min int }

func (rule *TemperatureAtLeast) Decode(params map[string]any) error {
    raw, ok := params["min"]
    if !ok { return errors.New("missing min") }
    num, _ := raw.(float64)
    rule.Min = int(num)
    return nil
}

func (rule *TemperatureAtLeast) Run(_ context.Context, ev Evaluator) (bool, error) {
    cur, ok := ev.Fact("temperature")
    if !ok { return false, nil }
    return cur.(int) >= rule.Min, nil
}
```

Register at boot (the registry is the allow-list; never a global):

```go
registry := rules.NewRegistry()
registry.Register("temperatureAtLeast", func() rules.Rule { return &TemperatureAtLeast{} })
remy.RegisterInstance(inj, registry)
```

Decode stored config and evaluate (validate at author/save time, not lazily):

```go
tree, err := rules.DecodeTree(registry, jsonBytes) // unknown type anywhere -> ErrUnknownRuleType
if err != nil {
    return fmt.Errorf("decode rule tree: %w", err)
}
matched, err := tree.Evaluate(ctx, evaluator, rules.WithObserver(auditor))
```

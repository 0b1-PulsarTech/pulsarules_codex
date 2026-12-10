Variables are data, not code:

```go
defs := []tplate.VariableDef{
    {Name: "customer_name", Type: tplate.VarString, Source: "customer.name"},
    {Name: "amount", Type: tplate.VarCurrency, Source: "budget.amount"},
}
```

Build the engine from defs + a resolver:

```go
resolver := tplate.MapResolver(map[string]any{
    "customer.name": "Ada",
    "budget.amount": money.FromMinor(1_500_00, money.BRL),
})
engine := tplate.New().FromDefs(defs, resolver)
```

System render (validate at save; render at send; missing var is an error):

```go
vars, err := engine.ApplyTemplateOnMessage(ctx, &body) // missingkey=error
if err != nil {
    return fmt.Errorf("render template: %w", err)
}
```

Positional external target (named `{{"{{"}}vars}}` -> positional `{{"{{"}}1}},{{"{{"}}2}}`; reject conditions/logic
the target does not support):

```go
compiled := tplate.CompileToPositional(body, defs)
```

Hidden variables resolved separately, never inlined:

```go
hidden, err := engine.RetrieveHiddenVariables(ctx, []tplate.HiddenVariable{{"{{"}}Name: "tracking_id"}})
```

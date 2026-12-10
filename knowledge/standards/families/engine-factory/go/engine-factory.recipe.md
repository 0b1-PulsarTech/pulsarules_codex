```go
type EngineFactory struct {
    client  Client
    catalog Catalog
}

func NewEngineFactory(client Client, catalog Catalog) *EngineFactory {
    return &EngineFactory{client: client, catalog: catalog}
}

func (factory *EngineFactory) New(input RunInput) *Engine {
    return &Engine{client: factory.client, catalog: factory.catalog, input: input}
}

func (engine *Engine) Run(ctx context.Context) (Result, error) {
    // engine owns only per-run state; shared dependencies are read-only here.
    return engine.render(ctx)
}
```

Bad, a package-level engine that rebuilds dependencies and keeps run state between calls:

```go
var engine = &Engine{client: NewClient(), catalog: LoadCatalog()}

func Handle(ctx context.Context, input RunInput) (Result, error) {
    engine.input = input
    return engine.Run(ctx)
}
```

Good, one factory for the process and a fresh engine per run:

```go
result, err := factory.New(RunInput{ID: id}).Run(ctx)
```

For an end-to-end test the factory is the `NewEngine(t)` of `[[integration-tests]]`: the test boots
a fresh engine per case from it, following that skill's E2E guidance.

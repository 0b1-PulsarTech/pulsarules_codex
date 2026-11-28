---
id: engine-factory
name: Engine and EngineFactory
description: A per-execution engine is created by a stable factory that holds the long-lived dependencies; the engine owns only per-run state.
tags:
    - go
    - architecture
dependencies:
    - dependency-injection
---

# Engine and EngineFactory

> Separate what lives for the process from what lives for one execution. The factory holds the
> long-lived dependencies (clients, catalogues, configuration) and is built once; each run asks it for
> a fresh engine that carries only that run's state.

Applies to: work that runs many times with per-run state over shared dependencies (a render, an import,
a test server).

{{define "when"}}
- Each run needs its own mutable state but shares expensive dependencies.
- An end-to-end test must boot a fresh server per case.
{{end}}

{{define "recipe"}}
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
{{end}}

{{define "forbidden"}}
- An engine that rebuilds long-lived dependencies on every run.
- Per-run state stored on the factory, or an engine shared across concurrent runs.
- A package-level singleton engine.
{{end}}

{{define "validation"}}
- [ ] The factory is constructed once with its dependencies; each run gets its own engine.
- [ ] Per-run state lives on the engine only.
{{end}}

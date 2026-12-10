Package layout (or `internal/infra/providers/<name>/` in a single-module repo):

```
internal/infra/fetchers/<name>fetch/
├── fetcher.go    # Fetcher struct + Code()/DisplayName()/Sync methods
├── client.go     # HTTP calls via httpdatasource.Client, cache-aware
├── url.go        # endpoint builders (URLs come from config)
├── dto.go        # package-local API DTOs; never exported
├── mapper.go     # dto -> domain SyncDelta
└── di.go         # Register(inj, baseURL, lang)
```

Implement the Strategy port:

```go
type Fetcher struct {
    http    httpdatasource.Client
    cache   cachestore.Cache
    baseURL string
    lang    string
}

func New(http httpdatasource.Client, cache cachestore.Cache, baseURL, lang string) *Fetcher {
    return &Fetcher{http: http, cache: cache, baseURL: baseURL, lang: lang}
}

func (fetcher *Fetcher) Code() domain.ProviderID { return "<name>" }

func (fetcher *Fetcher) SyncByDate(ctx context.Context, day time.Time) (domain.SyncDelta, error) {
    raw, err := fetcher.fetch(ctx, scheduleURL(fetcher.baseURL, day, fetcher.lang))
    if err != nil {
        return domain.SyncDelta{}, err
    }
    var dto apiResponse
    if err := json.Unmarshal(raw, &dto); err != nil {
        return domain.SyncDelta{}, fmt.Errorf("<name>fetch: decode: %w", err)
    }
    return mapResponse(dto), nil
}
```

DI registers both the concrete and the Strategy binding the set consumes:

```go
func Register(inj remy.Injector, baseURL, lang string) {
    remy.RegisterConstructorArgs2(inj, remy.Factory[*Fetcher],
        func(http httpdatasource.Client, cache cachestore.Cache) *Fetcher {
            return New(http, cache, baseURL, lang)
        })
    remy.RegisterConstructorArgs1(inj, remy.Factory[domain.Strategy],
        func(fetcher *Fetcher) domain.Strategy { return fetcher })
}
```

Wire in bootstrap (the only switchboard):

```go
for _, pc := range conf.Providers {
    if !pc.Enabled { continue }
    switch pc.Code {
    case domain.ProviderFoo:
        foofetch.Register(inj, pc.BaseURL, pc.Language)
    }
}
```

Add config:

```toml
[[providers]]
code     = "foo"
enabled  = false
base_url = "https://api.example.com"
language = "en"
```

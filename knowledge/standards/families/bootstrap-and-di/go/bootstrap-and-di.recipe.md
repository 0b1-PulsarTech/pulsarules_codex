Thin `main()` (~15-20 lines):

```go
func main() {
    slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

    conf, err := configload.Load("conf.toml", defaults(), envUpdater())
    if err != nil {
        panic(fmt.Errorf("load config: %w", err))
    }

    db, err := bootstrap.OpenDB(conf)
    if err != nil {
        panic(fmt.Errorf("open db: %w", err))
    }

    if conf.RunMigrations {
        if err := bootstrap.ApplyMigrations(db); err != nil {
            panic(fmt.Errorf("apply migrations: %w", err))
        }
    }

    inj := remy.NewInjector(remy.Config{DuckTypeElements: true})
    remy.RegisterInstance(inj, conf)
    remy.RegisterInstance(inj, db)

    bootstrap.DoInjections(inj, conf)

    srv := bootstrap.NewWebServer(conf, inj)
    if err := srv.Run(); err != nil {
        panic(fmt.Errorf("run server: %w", err))
    }
}
```

Graceful shutdown: derive `ctx` from `signal.NotifyContext` with `SIGINT`+`SIGTERM` only - the two
signals a process can actually intercept; `SIGKILL`/`SIGSTOP` cannot be caught, so listing them is
dead code. Drain the server (HTTP `Shutdown`, gRPC `GracefulStop` raced against a timeout), then
close long-lived singletons in reverse construction order. Register each singleton's close via
`defer` immediately after constructing it: LIFO then drains the server first (registered last, so it
runs first) and closes earlier-constructed singletons last. `shutdownTimeout` is a hardcoded named
constant, not a config knob.

```go
const shutdownTimeout = 30 * time.Second // not a config knob

func main() {
    // SIGINT/SIGTERM only: the two signals a process can intercept and act on.
    ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
    defer stop()

    var shutdownErr error // accumulated by errors.Join; logged once, at the very end

    conf, err := configload.Load("conf.toml", defaults(), envUpdater())
    if err != nil {
        panic(fmt.Errorf("load config: %w", err))
    }

    db, err := bootstrap.OpenDB(conf)
    if err != nil {
        panic(fmt.Errorf("open db: %w", err))
    }
    defer func() {
        if cerr := db.Close(); cerr != nil {
            shutdownErr = errors.Join(shutdownErr, fmt.Errorf("close db: %w", cerr))
        }
    }()

    inj := remy.NewInjector(remy.Config{DuckTypeElements: true})
    remy.RegisterInstance(inj, conf)
    remy.RegisterInstance(inj, db)
    bootstrap.DoInjections(inj, conf)

    grpcSrv := bootstrap.NewGRPCServer(inj)
    defer gracefulStopGRPC(grpcSrv, shutdownTimeout)

    srv := bootstrap.NewWebServer(conf, inj)
    defer func() {
        shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
        defer cancel()
        if serr := srv.Shutdown(shutdownCtx); serr != nil {
            shutdownErr = errors.Join(shutdownErr, fmt.Errorf("shut down server: %w", serr))
        }
    }()

    if runErr := srv.Run(ctx); runErr != nil && !errors.Is(runErr, http.ErrServerClosed) {
        shutdownErr = errors.Join(shutdownErr, fmt.Errorf("run server: %w", runErr))
    }

    if shutdownErr != nil {
        // main() is the top of the chain: logging (not returning) is correct here (see [[logging]]).
        slog.Error("shutdown", slog.String("error", shutdownErr.Error()))
    }
}

func gracefulStopGRPC(srv *grpc.Server, timeout time.Duration) {
    done := make(chan struct{})
    go func() {
        srv.GracefulStop()
        close(done)
    }()

    select {
    case <-done:
    case <-time.After(timeout):
        srv.Stop()
    }
}
```

`os.Exit(1)`/`log.Fatalf` mid-cleanup skips every remaining deferred close - that is why each step is
wrapped (`fmt.Errorf("<action verb>: %w", err)`) and folded with `errors.Join` instead of exiting or
logging as each step fails: one accumulated error, one `slog.Error` call, and every close still runs.

Background work that must keep draining after the server stops accepting - e.g. an in-flight
scheduler/relay - runs on a context derived with `context.WithoutCancel(ctx)` (see [[concurrency]]),
cancelled only once the server has finished shutting down, and bounded by the same
`shutdownTimeout` so a wedged worker cannot hang the process forever.

Per-layer orchestration (`internal/bootstrap/register_injections.go`):

```go
func DoInjections(inj remy.Injector, conf appconf.Config) {
    registerInfra(inj, conf)   // repositories, adapters -> singletons
    registerDomain(inj)        // use cases -> factories (carry the request principal)
    registerInterop(inj)       // facades -> singletons
}
```

Lifetime rules:

```go
// Stateless / long-lived -> singleton.
remy.RegisterInstance(inj, db)
remy.RegisterConstructorArgs1(inj, remy.Singleton[*httpdatasource.Client], httpdatasource.New)

// Per-request -> factory (carries the request-scoped principal / tx state).
remy.RegisterConstructorArgs2(inj, remy.Factory[UseCase], NewUseCase)
```

Past three registrations a feature is a `Module` ([[dependency-injection]]): one value that carries
its own registrations, registered in a single call. The `With*` helpers take an error-returning
constructor (`func(Dep) (T, error)`), unlike the `RegisterConstructorArgsN` form, whose non-`Err`
variant takes a plain constructor: a `func() *Store` passed to `WithConstructor` does not compile.

```go
func userModule() remy.Module {
    return remy.NewModule(
        remy.WithConstructor(remy.Singleton[*Store], NewStore),      // func() (*Store, error)
        remy.WithConstructor1(remy.Factory[*Service], NewService),   // func(*Store) (*Service, error)
    )
}

// In bootstrap, one call registers the whole feature. registerDomain calls this
// inside the void DoInjections above, and a bad wire-up is boot-fatal, so it panics
// rather than returning - same as the composition root's other failures.
func registerUser(inj remy.Injector) {
    if err := remy.RegisterModule(inj, userModule()); err != nil {
        panic(fmt.Errorf("register user module: %w", err))
    }
}
```

Config-driven impl selection - only in bootstrap:

```go
switch conf.Database.Driver {
case "mysql":
    repomysql.Register(inj, db)
default:
    reposqlite.Register(inj, db)
}
```

One composition root, app-root seams. The monolith has exactly one composition root (`cmd/<app>`): it
calls infra `RegisterAndInit` once, then each module's `DoInjections`. Each app exposes its `DoInjections`
(and a `Routers` builder) from its root package - imported by app name (e.g. `apps/api/inbox`),
not a `bootstrap` subpackage - and ships no `main`, DB, or server of its own.

```go
// cmd/<app>/main.go - the only composition root.
inj := remy.NewInjector(remy.Config{DuckTypeElements: true})
infra.RegisterAndInit(inj, conf)        // once
inbox.DoInjections(inj, conf)           // each module's app-root seam
contacts.DoInjections(inj, conf)

srv, err := webserver.NewHTTPServer(conf, inj,
    inbox.Routers, contacts.Routers) // see below
```

Transport wiring is not global state. Objects consumed only by the composition root's HTTP server
(routers) are not registered in the main injector. Each app exposes a local builder; `NewHTTPServer`
collects every `app.Routers()` and derives the mux from each router's `GroupName()`. The main injector
holds only the domain/infra collaborators resolved in many places.

```go
// apps/api/inbox/routers.go
func Routers(inj remy.Injector, conf appconf.Config, mws ...httpwrap.Middleware) ([]httpwrap.RouterContract, error) {
    handlers, err := remy.Get[Handlers](inj) // build locally; not stored on the injector
    if err != nil {
        return nil, fmt.Errorf("build inbox routers: %w", err)
    }
    return []httpwrap.RouterContract{handlers.WithMiddlewares(mws...)}, nil
}
```

Request-scoped resolution. For a per-request use case, resolve from the request context with
`remy.GetWithContext[T](inj, ctx)`; the use-case factory reads the caller from the ctx-injected principal.

```go
svc, err := remy.GetWithContext[contacts.Service](inj, ctx) // factory reads the principal from ctx
```

Collaborators take concrete deps. A use case / service / repository constructor takes concrete
collaborators (`NewUseCase(repo Repository, clk Clock)`), never `remy.Injector` / `DependencyRetriever`;
those are resolved at the root. The one exception is the composition seam itself (`DoInjections`, an app
`Routers(inj, ...)` builder) - that is the root owning wiring, not a collaborator reaching in.

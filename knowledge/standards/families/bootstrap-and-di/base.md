---
family: bootstrap-and-di
languages: [go]
---

# Bootstrap and DI family

## Applies to

Reference tools: `remy` (goremy-di) with `Config{DuckTypeElements: true}`; a config loader.

## Clauses

### thin-main

Keep `main()` thin, following config -> DB -> migrations -> injector -> server.

### no-load-time-side-effects

Call `slog.SetDefault` only in the binary, never in a library.

- Forbidden: Side effects in `init()` or at package load.

### one-injector-ordered

Use one injector, with infra, domain and interop registered in that order via `DoInjections`.

### concrete-deps

Choose singletons or factories correctly, and give constructors concrete deps, never `remy.Injector`/`DependencyRetriever` (only the composition seam may read the injector).

### no-service-locator

Never store the injector on a struct for a later `Get`; call `remy.Get`/`remy.GetWithContext` only in bootstrap, an app-root seam (`DoInjections`/`Routers`), a constructor, or a handler's first lines.

### single-composition-root

Have one composition root (`cmd/<app>`); apps expose `DoInjections`/`Routers` from their root package, never from a `bootstrap` subpackage, and ship no `main`/DB/server of their own.

### local-routers

Build routers locally via `app.Routers()`, never registering a router (a transport-only object) in the main injector.

### request-scoped-resolution

Resolve per-request use cases with `remy.GetWithContext[T](inj, ctx)`.

### config-selection-in-bootstrap

Select the implementation by config, never with a `switch driver`/`switch code` outside bootstrap.

- Check: Config-driven impl selection happens only in bootstrap.

### signal-context

Derive `ctx` from `signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)` with `defer stop()`, and no other signal (`SIGKILL` cannot be intercepted, so it is dead code).

### bounded-shutdown

Make `shutdownTimeout` a hardcoded named constant (`30 * time.Second`), not config-driven, and race gRPC `GracefulStop()` against it, falling back to `Stop()`.

### close-in-reverse-order

Drain the server before long-lived singletons (DB pool, cache client) close, close them in reverse construction order, and register each close via `defer` right after construction.

### accumulate-shutdown-errors

Wrap each shutdown step (`fmt.Errorf("<verb>: %w", err)`), fold it with `errors.Join`, and log once via `slog.Error` in `main()`; never `os.Exit(1)`/`log.Fatalf` mid-cleanup or log each step's error as it happens.

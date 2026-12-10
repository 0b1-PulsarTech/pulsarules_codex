---
family: dependency-injection
languages: [go]
---

# Dependency injection family

## Applies to

Applies to: wiring services, repositories, facades, and routers. Canonical reference:
`github.com/wrapped-owls/goremy-di/remy`.

## Clauses

### register-constructors-only

Use `RegisterConstructor*` only. If a constructor has N dependencies, use
`RegisterConstructorArgsN[Err]` so the injector resolves them from the graph.

- Check: Only `RegisterConstructor*` used; `RegisterSingleton(func)` absent.

- Forbidden: `RegisterSingleton(func(ret DependencyRetriever)...)` - an opaque factory that defeats the DI graph.

### consumer-declared-interfaces

Each use-case package declares the smallest interface it needs (consumer-defined interfaces);
the use-case `di.go` is one-liner-per-type.

- Check: Use-case packages declare consumer-defined interfaces; `di.go` is one-liner-per-type.

### repository-di-bindings

A repository `di.go` registers both the concrete binding and the interface binding the use case
consumes; the interface binding is what use cases actually consume.

- Check: Repo `di.go` registers concrete + interface bindings.

### bootstrap-owns-selection

The bootstrap (`internal/bootstrap/injections.go` or `register_injections.go`) is the only place
that switches on a config-driven selector (dialect, driver, provider code). No `switch driver`
inside a repo `di.go`; no `switch code` inside a provider `di.go`.

- Forbidden: Global `var inj = NewInjector(...)`; a `switch driver`/`switch code` outside bootstrap.

- Check: Impl/dialect/provider selection happens only in bootstrap.

### singleton-or-factory

Lifetime: `Singleton[T]` for stateless/long-lived (DB, HTTP client, mailer, registry);
`Factory[T]` for per-request (the principal, tx-carrying repos, request logger). Use a `Module`
when a feature has more than 3 registrations.

### constructors-take-dependencies

Constructors take every dependency as a parameter; never read globals mid-method, never store
the injector for later `Get`.

- Forbidden: Storing the injector on a struct for later `Get`.

- Check: Singletons vs factories chosen correctly; constructors take all deps.

### inject-at-resolve-time

To inject something at resolve time, use typed pairs - `GetWithPairs` with
`remy.NewBindEntry(value)` (or `NewBindEntryTagged(value, tag)` when the bind is tagged) - over
a `GetWith(callback)` that hides what is being added.

### injector-built-once

The injector is built once in `cmd/<binary>` (`serve.go`/`main.go`), populated by bootstrap, and
consulted only to resolve the top-level service.

- Check: No injector stored on a struct; no `Get` outside bootstrap/constructor/handler-first-lines.

- Forbidden: Service-locator usage outside bootstrap; application code querying the injector instead of
  receiving deps through constructor parameters.

### keep-duck-typing-enabled

Keep `Config{DuckTypeElements: true}` on: it is what resolves a consumer-declared port to the
concrete that satisfies it structurally, which [[interop]] depends on for every facade. Its scan
costs nothing on a concrete `Get` or on an interface `Get` that hits a direct bind - only an
interface resolve that misses one pays it. Add `Config{MultiBinding: true}` alongside it when
code must also list every bind under a tag, read through the `GetAll` family. `MultiBinding`
answers "list them"; it is not a cheaper substitute for structural discovery.

- Forbidden: Reaching for `MultiBinding`/`GetAll` to satisfy an interface-discovery `Get`, which is what
  `DuckTypeElements` resolves.

- Forbidden: `Get[*concreteType](ret)` inside a registered factory; defeats duck-typing and hides the dep.

- Check: `DuckTypeElements` stays on wherever a port is resolved structurally; `MultiBinding` is added
  for listing, never substituted for discovery.

### decorate-unowned-binds

Layer a cross-cutting concern (retry, tracing, audit) onto a bind whose registration you do not
 own with `remy.Decorate[T](bind, decorator)`; it keeps the wrapped bind's kind and lifecycle, so
 a `Factory` is decorated on every build and a `Singleton` exactly once. Where you do own the
 registration, plain constructor composition - the wrapper struct taking the inner port as a
 constructor parameter - stays the default (see [[retry-backoff]]); reach for `Decorate` when
 rewriting the original registration is not yours to do.

- Forbidden: Re-registering a bind this package does not own to add a cross-cutting concern, instead of
  layering it with `remy.Decorate`.

- Check: A bind whose registration this code does not own is layered via `remy.Decorate`, not a
  duplicate registration.

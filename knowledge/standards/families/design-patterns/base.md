---
family: design-patterns
languages: [go]
---

# Design patterns family

## Clauses

### subscription-handle-fan-out

Ephemeral in-process fan-out (live subscribers, presence, typing) MUST register through a
subscription handle: `Subscribe(ctx)` returns a handle whose `Close` is idempotent and is tied to
the subscriber's end of life with `context.AfterFunc`; the registry holds the subscription strongly
until `Close`. `weak.Pointer` is NEVER the lifecycle; it is allowed only as a leak guard behind the
same handle, for an observer with no end-of-life signal that the subject must not keep alive. A
durable side effect goes through the outbox, NEVER this handle.


### no-singleton

No Singleton or package-level var; use DI (see [[code-smells]]).

### composition-not-inheritance

Use composition, never Template-Method behavioral inheritance or embedding for behavior.

### typed-registry-not-reflection

Use typed registries, never reflection-based dispatch.

### no-service-locator

Collaborators take concrete deps; only the composition seam may read the injector, so none takes or
stores a `remy.Injector`/`DependencyRetriever`.

### one-composition-root

An app wires through a `DoInjections` seam under the one composition root, never its own
`main`/DB/server.

### typed-enums-not-fsm

Use typed-string enums + explicit transitions, never FSM state objects.

## Approved

| Pattern   | Use it for                                                             | Reference                                                 |
|-----------|------------------------------------------------------------------------|-----------------------------------------------------------|
| Adapter   | Wrap every external dependency behind a consumer-declared port         | [[grpc-adapter]], [[external-provider]], [[http-clients]] |
| Strategy  | Behavior variants (providers, rule types, routing) selected at runtime | [[external-provider]], [[rule-engine]]                    |
| Registry  | Type-keyed constructors; reflection-free permission schemas            | [[rule-engine]], [[permission-schema]]                      |
| Facade    | Cross-module calls; provider unaware of consumer                       | [[interop]], [[module-boundaries]]                        |
| Decorator | Resilience over a port (retry, tracing)                                | [[retry-backoff]], [[observability]]                      |
| Composite | `And`/`Or` rule selectors; permission set composition                  | [[rule-engine]], [[authorization]]                        |
| Observer  | Ephemeral in-process fan-out (subscription handle, Close on ctx)       | [[observer-subscription]]                                 |

A Facade is more than a call seam: its contract carries only weak, static connascence - a small named
interface plus typed DTOs (Connascence of Name + Type). Keep positional arguments, magic values, shared
algorithms, and every form of dynamic connascence (call order, timing, shared mutable state) behind the
boundary, and collapse the consumer's fan-out to one stable port. See [[module-boundaries]].

## Rejected

| Anti-pattern                                 | Reject because                              | Use instead                      |
|----------------------------------------------|---------------------------------------------|----------------------------------|
| Singleton / global state                     | [[code-smells]]: no package-level var       | Constructor-based DI             |
| Template-Method behavioral inheritance       | [[types]]: composition over inheritance     | Composition                      |
| Reflection-based dispatch                    | [[authorization]]: reflection-free          | Typed registries                 |
| Service Locator (injector in a collaborator) | [[dependency-injection]]                    | Concrete deps via constructors   |
| FSM state objects                            | [[types]]: typed enums over FSM objects     | Typed-string enums + transitions |

Constructor DI, concretely: the monolith has one composition root (`cmd/<app>`) - it calls infra
`RegisterAndInit` once, then each module's `DoInjections`. Collaborator constructors (use cases,
services, repositories) take concrete deps, never `remy.Injector`/`DependencyRetriever`. The one place
that legitimately reads the injector is the composition seam itself (`DoInjections`, an app
`Routers(inj, ...)` builder) - the root owning wiring, not a collaborator reaching in. See
[[bootstrap-and-di]].

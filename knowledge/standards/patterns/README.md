# `patterns/`

Implementation recipes - the **how**. Each file shows how to apply the rules with working,
self-contained Go code. Code uses generic placeholders (`Foo`, `Bar`, the caller's domain type);
named tools (`remy`, `ent`, `sqlc`, `atlas`, `goverter`, `Fuego`, ...) appear as
canonical reference implementations, not requirements.

Patterns are known-good recipes for recurring problems - mandatory in shape, adaptable in detail.
They are grouped into themed subdirectories; the ID in each file's frontmatter is the canonical
reference used in `skills.yaml` composition lists.

## `bootstrap/` - wiring, DI, and app skeleton

| Pattern                                                    | Topic                                     |
|------------------------------------------------------------|-------------------------------------------|
| [app-skeleton.md](../families/app-skeleton/go/app-skeleton.md) | New deployable binary skeleton            |
| [bootstrap-and-di.md](../families/bootstrap-and-di/go/bootstrap-and-di.md) | Wiring main -> config -> DB -> server     |
| [config-layout.md](../families/config-layout/go/config-layout.md) | Typed Config + env binder                 |
| [embedded-migrations.md](../families/embedded-migrations/go/embedded-migrations.md) | Embed SQL + in-house runner               |

## `domain/` - use cases, domain logic, and bounded output shapes

| Pattern                                                  | Topic                                        |
|----------------------------------------------------------|----------------------------------------------|
| [usecase-layout.md](../families/usecase-layout/go/usecase-layout.md)           | Use-case struct + per-action files + port    |
| [user-from-context.md](../families/user-from-context/go/user-from-context.md)     | Per-request principal from JWT context       |
| [permission-schema.md](../families/permission-schema/go/permission-schema.md)         | Per-module reflection-free permission schema |
| [proposal-window.md](../families/proposal-window/go/proposal-window.md)         | Sliding-window bounded numeric value         |
| [template-engine.md](../families/template-engine/go/template-engine.md)         | Variable-registry render engine              |
| [rule-engine.md](../families/rule-engine/go/rule-engine.md)                 | Data-driven JSON rule selection + registry   |
| [coded-errors.md](../families/coded-errors/go/coded-errors.md)               | One coded base error + one transport table   |
| [bit-flag-enum.md](../families/bit-flag-enum/go/bit-flag-enum.md) | Flags as bits with a Has method              |

## `infra/` - persistence, transport, and external integration recipes

| Pattern                                                      | Topic                                         |
|--------------------------------------------------------------|-----------------------------------------------|
| [ent-schema.md](../families/ent-schema/go/ent-schema.md) | Schema-as-code entity authoring (ent)         |
| [sqlc-queries.md](../families/sqlc-queries/go/sqlc-queries.md)                     | Typed query authoring (sqlc)                  |
| [goverter-mapping.md](../families/goverter-mapping/go/goverter-mapping.md) | Compile-time row -> DTO mapping               |
| [repository-layout.md](../families/repository-layout/go/repository-layout.md)           | sqlc + repo struct + goverter mapper          |
| [grpc-adapter.md](../families/grpc-adapter/go/grpc-adapter.md)                     | Wrap a proto client / serve gRPC              |
| [rest-adapter.md](../families/rest-adapter/go/rest-adapter.md)                     | Expose a use case over REST                   |
| [observability.md](../families/observability/go/observability.md) | Tracing abstraction; OTel adapter at infra    |
| [retry-backoff.md](../families/retry-backoff/go/retry-backoff.md)                   | Exponential backoff + jitter decorator        |
| [transactions.md](../families/transactions/go/transactions.md) | Mandatory multi-write transactions            |
| [event-sink-worker.md](../families/event-sink-worker/go/event-sink-worker.md) | Relay worker loop + idempotent Sink           |
| [external-provider.md](../families/external-provider/go/external-provider.md) | Strategy port + per-provider package + DI     |

## `testing/` - test harness and mock patterns

| Pattern                                                        | Topic                                       |
|----------------------------------------------------------------|---------------------------------------------|
| [integration-tests.md](../families/integration-tests/go/integration-tests.md) | DB-backed test harness + E2E engine factory |
| [colocated-mocks.md](../families/colocated-mocks/go/colocated-mocks.md) | `<source>_mock_test.go` recipe              |

## `architecture/` - structural and behavioural design patterns

| Pattern                                                   | Topic                                          |
|-----------------------------------------------------------|------------------------------------------------|
| [design-patterns.md](../families/design-patterns/go/design-patterns.md)     | Which classic patterns used / avoided          |
| [observer-subscription.md](../families/observer-subscription/go/observer-subscription.md) | Subscription handle, Close on ctx       |
| [strategy-set-registry.md](../families/strategy-set-registry/go/strategy-set-registry.md) | Strategy port + Set registry built at bootstrap |
| [sealed-step-pipeline.md](../families/sealed-step-pipeline/go/sealed-step-pipeline.md) | Sealed steps, fixed order, resumable runner |
| [engine-factory.md](../families/engine-factory/go/engine-factory.md)       | Stable factory creating a per-run engine       |
| [gradual-migration.md](../families/gradual-migration/go/gradual-migration.md) | Optional type-alias relocation across packages |

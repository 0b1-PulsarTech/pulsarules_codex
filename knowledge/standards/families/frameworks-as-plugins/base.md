---
family: frameworks-as-plugins
languages: [go]
---

# Frameworks and the database are plugins family

## Applies to

Applies to: introducing or wiring a web framework, ORM, DB driver, message broker, or other
third-party SDK. The boundary this protects is enforced by [[dependency-rule]] (inward-only) and the
Adapter discipline in [[design-patterns]]; the wiring mechanism is [[dependency-injection]]. See
[[database]], [[observability]] (the tracer is already chosen at `cmd`/infra).

## Clauses

### framework-is-a-plugin

A framework/DB/driver is a plugin behind a consumer-declared port: the domain depends on the port,
the adapter (in `internal/infra/**`) imports the framework and implements the port.

- Check: Domain depends on a port; the adapter imports the framework and implements it.

### framework-imports-confined

Framework, ORM runtime, and driver imports appear only in `cmd/**`, adapter packages, and
`internal/infra/**`. Entities and use cases import none of them (see [[dependency-rule]]).

- Forbidden: Importing a web framework, ORM runtime, DB driver, or vendor SDK inside `internal/domain/`.

- Check: Framework/ORM/driver imports confined to `cmd/**`, adapters, and `internal/infra/**`.

### select-at-composition-root

The concrete framework/DB/driver is selected at the one composition root (`cmd/<app>`); the rest of
the code names the port, never the concrete, so the plugin can be swapped without touching policy.

- Check: Concrete framework/DB chosen only at the composition root.

- Forbidden: Selecting the concrete framework/DB anywhere but the composition root (a `switch driver` outside
  bootstrap; see [[dependency-injection]]).

### no-framework-in-domain-types

No domain type embeds a framework base-type (no `gorm.Model`, no framework `BaseController`/context
embedding) and no domain struct carries framework-driven annotations/struct tags that bind it to a
library; persistence/transport tags live on the adapter's DTOs, not on entities.

- Forbidden: A domain entity embedding a framework base-type or carrying framework annotations/struct tags.

- Check: No framework base-type embedded in, and no framework annotation on, a domain type.

### defer-framework-decision

Defer the framework decision: keep the core runnable and testable with no framework on the import
path, so the choice can be made (or changed) late and proven by a plugin-swap test.

- Check: The core builds and tests with no framework on its import path.

- Forbidden: A use case that cannot run without the framework being present.

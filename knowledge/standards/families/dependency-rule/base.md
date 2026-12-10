---
family: dependency-rule
languages: [any]
---

# The Dependency Rule - inward-only layer dependencies family

## Applies to

Applies to: deciding which module/package/layer an import may live in, reviewing a cross-layer
import, and keeping the domain testable in isolation, in any language or framework. The vertical
layer-direction counterpart to [[module-boundaries]]'s horizontal facade rule; it generalizes
[[transport]] (which forbids only `net/http`/grpc/proto in the Go domain) to every detail. See
[[interop]], [[code-placement]], [[frameworks-as-plugins]], and `dependency-rule-go` for the Go
package-level denylist and its linter.

## Clauses

### dependencies-point-inward

Source dependencies point only inward: entities (innermost) depend on nothing outer; use cases
depend on entities and on consumer-declared ports, never on a concrete adapter; transport/infra
(outer) depend inward on the domain. An inner layer NEVER names anything in an outer layer.

- Forbidden: An import cycle that an inward-only direction would have prevented.

### domain-imports-no-infra

The domain module imports no persistence driver, ORM/query runtime, HTTP/RPC client or server,
proto/schema package, web framework, or other infrastructure/transport dependency - only the
platform standard library, the domain itself, and its own ports.

- Forbidden: A domain (entities/use-cases) module importing infra, transport, a DB driver, an ORM runtime, a
  proto/schema package, or a web framework.

- Check: No infra/transport/driver/ORM/proto/framework import inside the domain module.

- Check: The domain's import denylist is machine-checked (a linter/architecture test/verifier).

### cross-boundary-inward

Cross a boundary inward through an interface the inner layer declares (a consumer-declared port);
the outer layer implements it. Control flows outward while the source dependency points inward
(Dependency Inversion at the boundary).

- Forbidden: A use case depending on a concrete adapter instead of a consumer-declared port.

- Check: Cross-layer calls go inward through an inner-declared port; the outer layer implements it.

### domain-types-cross-boundaries

Data crossing a boundary is a plain domain type the inner layer owns - never a generated row
struct, proto message, ORM entity, or raw transport request/response shaped by an outer layer.

- Forbidden: An outer-shaped type (row/proto/ORM entity/raw transport request) crossing inward into the domain.

- Check: Only domain-owned types cross a boundary; no row/proto/ORM/raw-transport type leaks inward.

### pick-concrete-detail

Pick the concrete detail (driver, framework, transport) only at the composition root; the domain
stays unaware of which one was chosen (see [[frameworks-as-plugins]]).

- Check: The concrete detail is chosen at the composition root, not in the domain.

### no-business-decision-in-adapters

A business decision never lives in a repository, SQL, or an adapter: a rule that decides an outcome
(eligibility, a state transition, a limit) belongs to the use case or entity. The task brief names
where each rule lives.

- Forbidden: A business decision encoded in a repository, a SQL `WHERE`/`CASE`, or an adapter.

- Check: Repositories, SQL and adapters only store, fetch and translate; every business decision sits in
  the use case or entity.

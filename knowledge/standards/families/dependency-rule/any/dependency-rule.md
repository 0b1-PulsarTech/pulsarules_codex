---
id: dependency-rule
name: The Dependency Rule - inward-only layer dependencies
description: Source-code dependencies point only inward; the domain (entities + use cases) imports no infra, transport, persistence driver, ORM runtime, or framework package, so the business core stays independent of every detail. The vertical layer-direction counterpart to module-boundaries' horizontal facade rule. Language-neutral Clean Architecture; see dependency-rule-go for the Go-concrete instantiation.
tags:
    - architecture
    - layout
analyzers:
    - arch-boundary
target: rules/architecture/dependency-rule.md
---

# The Dependency Rule - inward-only layer dependencies

> Source-code dependencies cross a layer boundary in one direction only: inward, toward the business
> policy. The domain layer (entities + use cases) imports no infrastructure, transport, persistence
> driver, ORM runtime, or framework package; outer layers (transport, infra, the composition root)
> depend on the domain, never the reverse. The business core is independent of every detail that
> surrounds it.

## When

- Adding an import/dependency to a domain (entities/use-cases) module.
- Deciding where a type that touches a framework, driver, or transport belongs.
- Reviewing a diff for an inward-pointing dependency violation.
- Wiring the concrete detail at the composition root.

## Clauses

### dependencies-point-inward

### domain-imports-no-infra

### cross-boundary-inward

### domain-types-cross-boundaries

### pick-concrete-detail

### no-business-decision-in-adapters

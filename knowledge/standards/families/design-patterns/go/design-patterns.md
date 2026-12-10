---
id: design-patterns
name: Design patterns (approved vs rejected)
description: Approved patterns (Strategy, Adapter, Facade, Registry, Decorator, Composite, Observer) and rejected anti-patterns (Singleton, Template-Method inheritance, reflection dispatch, Service Locator, FSM state objects) with the rule each breaks.
tags:
    - go
    - architecture
dependencies:
    - dependency-injection
    - types
target: patterns/architecture/design-patterns.md
---

# Design patterns (approved vs rejected)

> The classic patterns this stack uses and the anti-patterns it rejects. Approved: Strategy, Adapter,
> Facade, Registry, Decorator, Composite, Observer. Rejected (with the rule each breaks):
> Singleton/global state, Template-Method inheritance, reflection dispatch, Service Locator, FSM
> state objects.

## Applies to

## When

- Reviewing a PR/design for architectural correctness.
- Adding a new pattern or external dependency.
- Choosing DI vs singleton, inheritance vs composition, reflection vs type-safety.

## Clauses

### subscription-handle-fan-out

### no-singleton

### composition-not-inheritance

### typed-registry-not-reflection

### no-service-locator

### one-composition-root

### typed-enums-not-fsm

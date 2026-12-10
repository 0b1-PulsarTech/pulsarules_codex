---
id: strategy-set-registry
name: Strategy plus Set registry
description: Variants chosen by data or configuration are a Strategy port plus a Set keyed by id, built at composition time and passed in; configuration lists the enabled ids and the only switch on a driver or mode code lives in bootstrap.
tags:
    - go
    - architecture
dependencies:
    - dependency-injection
target: patterns/architecture/strategy-set-registry.md
---

# Strategy plus Set registry

> When the variant is picked by data (a provider code, a mode, a rule type), model each variant as a
> small Strategy and collect them in a Set keyed by id. The Set is built once at composition time and
> handed to its consumers; the domain looks a variant up, it never switches on a code.

## Applies to

## When

- Two or more implementations of one behavior chosen by a code, a mode or a stored type.
- A `switch` on a provider, driver or rule code is growing in the domain.
- Configuration must enable or disable variants by id.

## Clauses

### no-global-strategies

### switch-only-in-bootstrap

### compose-once-fail-on-unknown

### no-reflection-lookup

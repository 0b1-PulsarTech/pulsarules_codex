---
id: module-boundaries
name: Module boundaries - cohesion, coupling, connascence
description: Keep cohesion high inside a module and connascence weak across its facade - cross-module contracts carry only Connascence of Name and Type (named interfaces + typed DTOs), with stronger and dynamic connascence kept behind the boundary; derive modules from workflows, not entities.
tags:
    - go
    - architecture
    - modularity
linters:
    - depguard
analyzers:
    - import-cycle
target: rules/architecture/module-boundaries.md
---

# Module boundaries - cohesion, coupling, connascence

> Maximize cohesion within a module; minimize connascence across its facade. A cross-module contract
> carries only the weakest, most static connascence - Connascence of Name and Type (a stable named
> interface plus typed DTOs). Everything stronger (Position, Meaning, Algorithm) and every form of
> dynamic connascence (execution order, timing, shared value, shared identity) stays behind the
> boundary.

## When

- Designing or reviewing a cross-module call or facade port.
- Deciding whether to split a package/module out or keep it whole.
- Naming a package or grouping code by cohesion.
- Reviewing coupling between modules for boundary violations.

## Clauses

### functional-cohesion

### route-through-facade

### facade-contract-weak-connascence

### refactor-strong-connascence

### facade-collapses-fan-out

### derive-modules-from-workflows

### split-module-out

### stay-on-main-sequence

### no-compat-shims

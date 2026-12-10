---
id: rule-engine
name: Rule engine (data-driven selection)
description: A domain-agnostic Rule/Evaluator interface; And/Or composites; a RuleTree with branches; a Registry of type-keyed constructors (no switch, no reflection); write-time validation against the registry; injected RunObserver and Debouncer.
tags:
    - go
    - engine
dependencies:
    - dependency-injection
target: patterns/domain/rule-engine.md
---

# Rule engine (data-driven selection)

> A domain-agnostic `Rule` (`Run`+`Decode`) and `Evaluator` interface; `AndSelector`/`OrSelector`
> composites; a `RuleTree` with `on_success`/`on_failure` branches and actions; a `Registry` of
> type-keyed constructors the consuming app registers (no `switch` in the lib, no `reflection`).
> Write-time validation: the registry is the allow-list, rejecting unknown types across the whole
> tree before persist. An injected `RunObserver` audits rule runs; an injected `Debouncer`
> coalesces rapid inputs.

## Applies to

## When

- Implementing dynamic/stored JSON rule configs (automation, conditions, branching, segments).
- Registering domain-specific rule types for a consuming app.
- Auditing why a rule did/didn't fire.
- Coalescing bursts of inputs before evaluation.

## Clauses

### compose-selectors

### rule-interface

### register-constructors

### validate-at-save

### inject-observer-debouncer

### registry-resolution

### facts-via-evaluator

### actions-through-use-case

### injected-registry

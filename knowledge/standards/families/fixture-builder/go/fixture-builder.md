---
id: fixture-builder
name: Fixture builder
description: Immutable, chainable test-fixture builders in a shared <pkg>test helper - New* seeds a valid baseline, each With* returns a copy so a base fixture branches without shared mutation, and a conformance assertion pins the produced type to the interface under test.
tags:
    - go
    - testing
dependencies:
    - testing
target: patterns/testing/fixture-builder.md
---

# Fixture builder

> Build test data with a small chainable builder, not a pile of struct literals copied across tests.
> `New*` seeds a valid baseline; each `With*` overrides one field and returns the builder so calls
> chain. Put it in a shared `<pkg>test` helper package so every test package reuses it instead of
> copy-pasting a fake. The subtle rule: make the builder immutable - each `With*` returns a copy - so
> a shared base fixture can be branched per test without one case mutating another's data.

## Applies to

## When

- Several tests (or several packages) need the same shaped fixture with small per-test variations.
- A test double / canned reader is being copied into more than one test package.
- A base fixture is branched into variants and must not share mutable state across cases.

## Clauses

### shared-helper-package

### valid-baseline-chainable

### immutable-builder

### clone-reference-fields

### conformance-assertion

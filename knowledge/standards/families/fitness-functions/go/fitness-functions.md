---
id: fitness-functions
name: Architecture fitness functions
description: Every architectural invariant is encoded as an automated, objective check that runs in CI - package-cycle detection, layer/import-direction rules, and complexity budgets via go-arch-lint/depguard/go-test - so structure fails the build instead of relying on reviewer vigilance.
tags:
    - go
    - architecture
    - build
dependencies:
    - build
linters:
    - depguard
    - go-arch-lint
target: rules/architecture/fitness-functions.md
---

# Architecture fitness functions

> An architecture fitness function is an automated, objective test of an architectural characteristic.
> Every structural invariant the handbook states - import direction, layer boundaries, no package
> cycles, complexity budgets - must be encoded as a machine check wired into the Taskfile lint target
> and the CI gate, so a violation fails the build rather than depending on a reviewer remembering it.

## When

- Adding or changing an architectural invariant (a boundary, a layer, an allowed import set).
- Standing up or extending the lint/test gate in CI.
- Reviewing whether a stated rule is actually enforced or only documented.

## Clauses

### invariant-has-check

### encode-checks-natively

### wire-into-ci

### commit-with-boundary

### keep-checks-objective

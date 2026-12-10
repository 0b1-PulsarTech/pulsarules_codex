---
id: sealed-step-pipeline
name: Sealed step pipeline
description: A fixed multi-step flow is a pipeline of sealed steps - each has a StepID, the interface is sealed by a private method, a builder fixes the order in code and filters by options, and the runner returns executed ids so a resumed run skips them.
tags:
    - go
    - architecture
dependencies:
    - types
target: patterns/architecture/sealed-step-pipeline.md
---

# Sealed step pipeline

> A flow with a fixed order of steps (import, provisioning, onboarding) is a pipeline: one type per
> step, a sealed interface so no outside package can add one, a builder that fixes the order in code,
> and a runner that reports which steps ran so a resumed run can skip them.

## Applies to

## When

- A flow of three or more ordered steps that may fail midway and be resumed.
- Steps are optional per run and filtered by options.

## Clauses

### sealed-fixed-order

### runner-reports-and-fails

### one-step-per-file

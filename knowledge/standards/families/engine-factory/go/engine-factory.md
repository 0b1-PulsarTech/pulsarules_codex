---
id: engine-factory
name: Engine and EngineFactory
description: A per-execution engine is created by a stable factory that holds the long-lived dependencies; the engine owns only per-run state.
tags:
    - go
    - architecture
dependencies:
    - dependency-injection
target: patterns/architecture/engine-factory.md
---

# Engine and EngineFactory

> Separate what lives for the process from what lives for one execution. The factory holds the
> long-lived dependencies (clients, catalogues, configuration) and is built once; each run asks it for
> a fresh engine that carries only that run's state.

## Applies to

## When

- Each run needs its own mutable state but shares expensive dependencies.
- An end-to-end test must boot a fresh server per case.

## Clauses

### build-dependencies-once

### run-state-on-the-engine

### no-singleton-engine

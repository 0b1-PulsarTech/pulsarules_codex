---
family: engine-factory
languages: [go]
---

# Engine and EngineFactory family

## Applies to

Applies to: work that runs many times with per-run state over shared dependencies (a render, an import,
a test server).

## Clauses

### build-dependencies-once

Build long-lived dependencies once, in the factory.


### run-state-on-the-engine

Keep per-run state on the engine; share no engine across concurrent runs.


### no-singleton-engine

No package-level singleton engine.

---
id: production-ops
name: Production operations
description: Touch production only through the release routine and the guarded exception flow - one session deploys, images pinned by digest, a snapshot first, verified with evidence, no hand-made data writes, secrets only through stdin.
tags:
    - process
    - production
target: rules/process/production-ops.md
---

# Production operations

> Production changes go through one owner of the environment, a repeatable routine and evidence.

## When

- Deploying a release or taking a snapshot.
- Any request that would write production data.
- Handling a secret.

## Clauses

### one-session-owns-environment

### pin-image-digest

### verify-before-deploy

### after-switch-verify

### write-through-guarded-api

### guarded-exception-flow

### secrets-through-stdin

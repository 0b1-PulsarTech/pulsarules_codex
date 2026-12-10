---
id: eventing
name: Eventing & outbox
description: Cross-boundary side effects go through a transactional outbox; deterministic idempotency keys; idempotent sinks deduped by a DB unique index; replay-safe projections.
tags:
    - go
    - eventing
dependencies:
    - concurrency
analyzers:
    - observer-subscription
    - observer-fanout-send
target: rules/infra/eventing.md
---

# Eventing & outbox

> Cross-boundary side effects go through a transactional outbox: a use case persists business state
> and a domain-event row in one transaction (never inline webhooks/HTTP); a relay claims due rows and
> fans out to idempotent sinks with backoff; projections (audit, timelines) are replay-safe via a
> deterministic idempotency key + unique index.

## When

- A use case triggers a side effect outside its boundary (notification, webhook, enrichment,
  integration).
- Building a relay/worker or an idempotent sink.
- Defining a domain event or the event catalog.
- Projecting an audit trail or handling an erasure/DSAR job.
- Choosing durable outbox vs ephemeral in-process fan-out.

## Clauses

### outbox-for-side-effects

### insert-event-in-same-transaction

### outbox-row-and-relay

### deliver-to-sinks

### idempotent-sink

### supervised-worker

### audit-projections-keyed

### ephemeral-fan-out-hub

### erasure-as-relay-jobs

### declare-topic-once

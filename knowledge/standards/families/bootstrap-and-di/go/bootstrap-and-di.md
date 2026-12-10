---
id: bootstrap-and-di
name: Bootstrap & DI
description: The composition root wiring main to config to DB to injector to server; per-layer Register* functions; bootstrap is the only switchboard.
tags:
    - go
    - bootstrap
    - di
dependencies:
    - dependency-injection
    - startup
    - config
composes:
    - app-skeleton
    - user-from-context
    - config-layout
    - embedded-migrations
target: patterns/bootstrap/bootstrap-and-di.md
---

# Bootstrap & DI

> The composition root: a thin `main()` wires config -> DB -> migrations -> injector -> server;
> per-layer `Register*` functions register infra (singletons) then domain (factories) then interop
> (facades); the bootstrap is the only switchboard for config-driven impl selection.

## Applies to

## When

- Wiring `main()` to config to DB to injector to server.
- Registering services/repositories/facades in the injector.
- Choosing singleton vs per-request factory lifetime.
- Switching dialect/driver/provider by config.
- Wiring signal handling and graceful shutdown for a long-running server.

## Clauses

### thin-main

### no-load-time-side-effects

### one-injector-ordered

### concrete-deps

### no-service-locator

### single-composition-root

### local-routers

### request-scoped-resolution

### config-selection-in-bootstrap

### signal-context

### bounded-shutdown

### close-in-reverse-order

### accumulate-shutdown-errors

---
id: rest-adapter
name: REST adapter
description: Expose a use case over REST with typed Input/Output DTOs driving OpenAPI; a parse-call-map-respond handler; a router contract with a permission guard; domain errors mapped to HTTP status by middleware.
tags:
    - go
    - transport
    - rest
dependencies:
    - transport
    - authorization
target: patterns/infra/rest-adapter.md
---

# REST adapter

> Expose a use case over REST with typed `Input`/`Output` DTOs that drive OpenAPI generation; a
> handler that parses -> calls the use case -> maps -> responds; routes registered through a router
> contract with a permission guard middleware; domain errors mapped to HTTP status by the
> middleware.

## Applies to

## When

- Exposing a use case over REST.
- Building request/response DTOs for OpenAPI.
- Registering routes with a per-route permission guard.
- Wiring the HTTP server's middleware chain.

## Clauses

### typed-input-output-dtos

### map-in-mappers

### handler-parse-call-map-respond

### service-constructor-field

### typed-router-contract

### permission-guard

### domain-error-type

### panic-recovery-middleware

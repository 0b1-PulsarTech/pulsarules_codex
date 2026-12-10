---
family: rest-adapter
languages: [go]
---

# REST adapter family

## Applies to

Reference tools: `Fuego` (OpenAPI-first web framework) via a thin web adapter.

## Clauses

### typed-input-output-dtos

Define typed `Input`/`Output` DTOs per route, tagged for validation, that drive OpenAPI generation.

### map-in-mappers

Map domain entities to and from those DTOs in `mappers.go`.

### handler-parse-call-map-respond

Have the handler follow parse -> call the use case -> map -> respond, as the only package importing the REST framework adapter, with no business logic in it and no proto/transport types leaking into the domain.

### service-constructor-field

Give the handler a service constructor field, not the use case's dependencies, resolving the request-scoped service from the request context so the use case carries the caller's principal.

### typed-router-contract

Register routes through a typed router contract, asserting `var _ web.RouterContract = Handlers{}`; never untyped registration (it loses OpenAPI generics) and never global routers or middleware.

### permission-guard

Apply a permission guard middleware to each route as a coarse fail-fast pre-check ahead of the call-site access gate, which is the authority (never decide permissions only in the handler).

### domain-error-type

Return the domain-error type and let the middleware map it to HTTP status, never hand-writing a status for a domain error.

### panic-recovery-middleware

Register a panic-recovery middleware ahead of every handler as a named exception to the general no-`recover()` rule (see [[errors]], [[concurrency]]): recover, log with `debug.Stack()` (the `bootstrap/scheduler.go` template), respond `500`, and let the request die alone.
The framework is not assumed to recover handler panics on its own; a `recover()` anywhere else in the REST stack is never allowed.

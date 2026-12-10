---
id: transport
name: Transport-agnostic use cases
description: Domain code imports no net/http/grpc/proto; handlers only parse -> call use case -> map -> respond.
tags:
    - go
    - transport
dependencies:
    - errors
linters:
    - depguard
target: rules/architecture/transport.md
---

# Transport-agnostic use cases

> Domain code imports no `net/http`, `grpc`, or proto; handlers only parse -> call use case -> map
> -> respond; the same use case is callable from HTTP, gRPC, GraphQL, CLI, or a background job
> unchanged.

## When

- Writing an HTTP or gRPC handler.
- Designing request/response DTOs vs domain entities.
- Deciding where validation vs business logic lives.

## Clauses

### use-case-imports-no-transport

### handler-shape

### handler-use-case-separation

### wire-format-validation

---
id: grpc
name: gRPC
description: Proto contracts in a sibling repo imported as a module; proto aliased <service>v<n>; consumer port wraps the client; server is a thin shell; proto never leaks into domain.
tags:
    - go
    - grpc
dependencies:
    - transport
    - interop
linters:
    - importas
    - depguard
analyzers:
    - grpc-unknown-code
enforced_by:
    "no-unknown-code": [grpc-unknown-code]
target: rules/infra/grpc.md
---

# gRPC

> Proto contracts live in a sibling proto repo, imported as a Go module (no `.proto` files or copied
> generated code here); proto packages aliased `<service>v<n>`; a consumer-declared port wraps the
> generated client; the gRPC server is a thin parse-call-map shell; proto types never leak into the
> domain.

## When

- Consuming a gRPC service.
- Implementing a gRPC server an app exposes.
- Importing proto packages/stubs.
- Mapping proto messages to domain entities.
- Choosing a `codes.*` status for an RPC error.
- Making an outbound gRPC client call.
- Configuring the gRPC server for production.

## Clauses

### proto-module

### proto-alias

### consumer-port

### adapter-shape

### server-thin-shell

### logic-in-use-case

### di-singleton

### map-errors-to-codes

### panic-recovery-interceptor

### outbound-deadline

### reflection-non-prod

### no-unknown-code


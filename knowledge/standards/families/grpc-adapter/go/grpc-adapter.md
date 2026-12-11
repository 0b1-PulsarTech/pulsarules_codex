---
id: grpc-adapter
name: gRPC adapter
description: Wrap a generated proto client behind a consumer-declared port; the server is a thin parse-call-map shell embedding Unimplemented...Server; proto never leaks into the domain.
tags:
    - go
    - transport
    - grpc
dependencies:
    - grpc
    - transport
target: patterns/infra/grpc-adapter.md
---

# gRPC adapter

> Wrap a generated proto client behind a consumer-declared port (adapter in `internal/infra/grpc/`);
> the gRPC server is a thin parse-call-map shell embedding `Unimplemented...Server`; proto types
> never leak into the domain.

Reference tools: a sibling proto module; `google.golang.org/grpc`.

## When

- Consuming a gRPC service.
- Implementing a gRPC server an app exposes.
- Mapping proto messages to domain entities.

## Clauses

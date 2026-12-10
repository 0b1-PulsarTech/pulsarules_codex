---
id: external-provider
name: External provider (Strategy + Adapter)
description: An external integration is a Strategy port; the concrete HTTP impl lives in a per-provider package with a fixed file set; DTOs unexported; mapping in mapper.go; bootstrap switches on the code.
tags:
    - go
    - integration
dependencies:
    - http-clients
    - dependency-injection
composes:
    - retry-backoff
target: patterns/infra/external-provider.md
---

# External provider (Strategy + Adapter)

> An external integration is a `Strategy` port; the concrete HTTP implementation lives under
> `internal/infra/fetchers/<name>fetch/` (or `internal/infra/providers/<name>/`) with a fixed file
> set; DTOs are unexported; mapping happens in `mapper.go`; the bootstrap is the only place that
> switches on the provider code.

## Applies to

## When

- Adding a new external HTTP fetcher/provider/integration.
- Onboarding a Strategy implementation behind a port.

## Clauses

### strategy-port

### fixed-file-set

### local-dtos

### mapper-file

### di-bindings

### providers-config

### url-builders

### retry-decorator

### no-hardcoded-urls

### bootstrap-switches-on-code

### gateway-only-http

### no-dto-leak

### mapper-tests

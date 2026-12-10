---
id: http-clients
name: HTTP clients
description: All outbound HTTP through one infra gateway; no http.DefaultClient; per-request timeouts; no TLS skip-verify; cache at the call site; retries are the caller's responsibility.
tags:
    - go
    - http
dependencies:
    - security
linters:
    - depguard
    - gosec
analyzers:
    - golangci-lint
    - http-client-timeout
    - url-path-escape
enforced_by:
    "every-client-has-timeout": [http-client-timeout]
    "escape-path-segments": [url-path-escape]
target: rules/infra/http-clients.md
---

# HTTP clients

> All outbound HTTP goes through one infra gateway package; no `http.Get`, no `http.DefaultClient`,
> no per-package HTTP setup; per-request timeouts; no TLS skip-verify; cache decisions at the call
> site, not in the client; retries are the caller's responsibility.

## When

- Making an outbound HTTP call.
- Adding a fetcher/provider/adapter that calls an external API.
- Deciding where HTTP setup lives.

## Clauses

### single-http-gateway

### client-interface

### calls-respect-context-and-timeout

### client-never-retries

### cache-at-call-site

### every-client-has-timeout

### escape-path-segments

### opt-in-tls-backend

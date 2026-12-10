---
family: external-provider
languages: [go]
---

# External provider family

## Applies to

Reference tools: the HTTP gateway pattern ([[http-clients]]); `remy` DI; an ID generator (`idgen`).

## Clauses

### strategy-port

Implement the external integration as a `Strategy` port: the concrete HTTP implementation satisfies `domain.Strategy`, the only integration point the use case depends on.

### fixed-file-set

Place the provider package under `internal/infra/fetchers/<name>fetch/` (or `internal/infra/providers/<name>/`) with the fixed file set: `fetcher.go`, `client.go`, `url.go`, `dto.go`, `mapper.go`, `di.go`.

### local-dtos

Keep the provider's API DTOs (`dto.go`) package-local; never export them.

### mapper-file

Convert DTOs to domain only in `mapper.go`, never elsewhere.

### di-bindings

Register both the concrete `*Fetcher` and the `domain.Strategy` binding it satisfies in `di.go`.

### providers-config

Declare each provider through a `[[providers]]` config table (`code`, `enabled`, `base_url`, `language`) instead of wiring it in code.

### url-builders

Keep the provider's endpoint list in `url.go` as named builders; no `doc.go`.

### retry-decorator

Wrap the provider's calls with a retry/backoff Decorator over the port when it can fail transiently (see [[retry-backoff]]); keep the use case unaware of retry.

### no-hardcoded-urls

Take URLs and language only from `url.go` and config, never hardcoded.

### bootstrap-switches-on-code

Switch on the provider code only in bootstrap, never inside the fetcher package.

### gateway-only-http

Make HTTP calls only through the gateway, with the cache consulted at the call site and retries never hidden inside the gateway or fetcher.

### no-dto-leak

Never leak provider DTOs into the domain.

### mapper-tests

Cover `mapper.go` with table-driven tests (happy path plus one edge case).

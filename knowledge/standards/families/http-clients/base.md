---
family: http-clients
languages: [go]
---

# HTTP clients family

## Applies to

Applies to: any outbound HTTP call.

## Clauses

### single-http-gateway

All outbound HTTP goes through a single `internal/infra/httpdatasource/` (or equivalent) gateway.
No `http.Get`, no top-level `http.DefaultClient`, no per-package `var client = &http.Client{...}`.

- Forbidden: `http.DefaultClient`; `http.Get`.

- Forbidden: A package-level `var client = &http.Client{...}`; the gateway holds its client as a
  constructor-built field.

- Forbidden: HTTP calls outside the fetcher/provider/discord-facade layer (the gateway's own users).

- Forbidden: `go run` to launch a daemon that makes HTTP calls - use the built binary.

- Check: One HTTP gateway package; no `http.DefaultClient`/`http.Get`; no per-package clients.

### client-interface

Define a `Client` interface (`Do(ctx, Request) (Response, error)`) with a `Request` carrying
Method, URL, Headers, Body, Timeout, and an optional CacheKey. The default impl uses `net/http`
with TLS 1.2+ and per-request timeouts.

- Check: `Client` interface with per-request timeout; `ctx` honored.

### calls-respect-context-and-timeout

Every `Do` call respects `ctx` cancellation and a per-request `Timeout`. Default 30s; override
per-call when an upstream is known to be slow.

### client-never-retries

The client does not retry. Retries with backoff are the caller's responsibility (a fetcher) so the
policy stays visible (see retry-backoff pattern).

- Forbidden: Hiding retries inside the gateway (policy stays visible at the caller).

- Check: Client does not retry; retries at the caller with backoff.

### cache-at-call-site

Cache decisions are at the call site, not in the client: the fetcher consults a cache before
issuing the request and writes through after. The HTTP gateway itself never caches. Two layers,
two responsibilities.

- Check: Cache at the call site, not in the gateway.

### every-client-has-timeout

Every client sets a timeout; only a streaming client (SSE, connect stream) is exempt, marked
`pulsarules:streaming <reason>`. `http-client-timeout` flags the rest.

- Check: No client without a timeout (`http-client-timeout`).

### escape-path-segments

A path segment built from data goes through the URL builder's escaping (`url.PathEscape`,
`url.JoinPath`, `encodeURIComponent`, `quote`, `Uri.encodeComponent`); `url-path-escape` flags an
identifier or field spliced into a path unescaped.

- Check: No id or other value spliced into a URL path unescaped (`url-path-escape`).

### opt-in-tls-backend

A non-default TLS backend (e.g. libcurl) is opt-in behind a `//go:build curl` tag; default builds
are CGO-free and do not require it.

- Check: No TLS skip-verify; non-default TLS behind a build tag; default builds CGO-free.

- Forbidden: TLS skip-verify. Ever. If a cert chain fails, fix the chain (`tls-verify-off`, see [[security]]).

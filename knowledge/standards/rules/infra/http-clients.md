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
    "6": [http-client-timeout]
    "7": [url-path-escape]
---

# HTTP clients

> All outbound HTTP goes through one infra gateway package; no `http.Get`, no `http.DefaultClient`,
> no per-package HTTP setup; per-request timeouts; no TLS skip-verify; cache decisions at the call
> site, not in the client; retries are the caller's responsibility.

Applies to: any outbound HTTP call.

{{define "when"}}
- Making an outbound HTTP call.
- Adding a fetcher/provider/adapter that calls an external API.
- Deciding where HTTP setup lives.
{{end}}

{{define "must"}}
1. All outbound HTTP goes through a single `internal/infra/httpdatasource/` (or equivalent) gateway.
   No `http.Get`, no top-level `http.DefaultClient`, no per-package `var client = &http.Client{...}`.
2. Define a `Client` interface (`Do(ctx, Request) (Response, error)`) with a `Request` carrying
   Method, URL, Headers, Body, Timeout, and an optional CacheKey. The default impl uses `net/http`
   with TLS 1.2+ and per-request timeouts.
3. Every `Do` call respects `ctx` cancellation and a per-request `Timeout`. Default 30s; override
   per-call when an upstream is known to be slow.
4. The client does not retry. Retries with backoff are the caller's responsibility (a fetcher) so the
   policy stays visible (see retry-backoff pattern).
5. Cache decisions are at the call site, not in the client: the fetcher consults a cache before
   issuing the request and writes through after. The HTTP gateway itself never caches. Two layers,
   two responsibilities.
6. Every client sets a timeout; only a streaming client (SSE, connect stream) is exempt, marked
   `pulsarules:streaming <reason>`. `http-client-timeout` flags the rest.
7. A path segment built from data goes through the URL builder's escaping (`url.PathEscape`,
   `url.JoinPath`, `encodeURIComponent`, `quote`, `Uri.encodeComponent`); `url-path-escape` flags an
   identifier or field spliced into a path unescaped.
8. A non-default TLS backend (e.g. libcurl) is opt-in behind a `//go:build curl` tag; default builds
   are CGO-free and do not require it.
{{end}}

{{define "examples"}}
Clauses 1 to 4 and 6 - one gateway with a per-request timeout; the client does not retry.

Bad:

```go
var client = &http.Client{}

func fetch(url string) (*http.Response, error) {
	return http.Get(url)
}
```

Good:

```go
type Request struct {
	Method  string
	URL     string
	Headers map[string]string
	Body    []byte
	Timeout time.Duration
}

type Client interface {
	Do(ctx context.Context, request Request) (Response, error)
}

func (gateway Gateway) Do(ctx context.Context, request Request) (Response, error) {
	ctx, cancel := context.WithTimeout(ctx, cmp.Or(request.Timeout, defaultTimeout))
	defer cancel()
	httpReq, err := http.NewRequestWithContext(ctx, request.Method, request.URL, bytes.NewReader(request.Body))
	if err != nil {
		return Response{}, fmt.Errorf("build request: %w", err)
	}
	return gateway.send(httpReq)
}
```

Clause 7 - an id with a slash must not reach another route.

Bad:

```go
func sessionURL(sessionID string) url.URL {
	return url.URL{Scheme: "https", Host: "api.example.test", Path: "/v1/sessions/" + sessionID}
}
```

Good:

```go
func sessionURL(sessionID string) url.URL {
	return url.URL{
		Scheme: "https", Host: "api.example.test",
		Path: "/v1/sessions/" + url.PathEscape(sessionID),
	}
}
```
{{end}}

{{define "forbidden"}}
- `http.DefaultClient`; `http.Get`.
- A package-level `var client = &http.Client{...}`; the gateway holds its client as a
  constructor-built field.
- HTTP calls outside the fetcher/provider/discord-facade layer (the gateway's own users).
- TLS skip-verify. Ever. If a cert chain fails, fix the chain.
- Hiding retries inside the gateway (policy stays visible at the caller).
- `go run` to launch a daemon that makes HTTP calls - use the built binary.
{{end}}

{{define "validation"}}
- [ ] One HTTP gateway package; no `http.DefaultClient`/`http.Get`; no per-package clients.
- [ ] `Client` interface with per-request timeout; `ctx` honored.
- [ ] No client without a timeout (`http-client-timeout`).
- [ ] No id or other value spliced into a URL path unescaped (`url-path-escape`).
- [ ] Client does not retry; retries at the caller with backoff.
- [ ] Cache at the call site, not in the gateway.
- [ ] No TLS skip-verify; non-default TLS behind a build tag; default builds CGO-free.
{{end}}

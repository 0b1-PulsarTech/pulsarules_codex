---
family: grpc
languages: [go]
---

# gRPC family

## Applies to

Applies to: consuming and serving gRPC. Canonical reference: a sibling `<project>proto` module
imported as `github.com/<org>/<project>proto/gen/<service>-go`.

## Clauses

### proto-module

Proto contracts live in the sibling proto repo and are imported as its Go module. Never commit
`.proto` files here; never copy generated Go - import the module and pin its version in
`go.mod`.

### proto-alias

Alias proto packages `<service>v<n>` (`foov1`, `foov1grpc`); `importas` enforces it.

### consumer-port

Consuming: declare a port interface in the use-case/domain package with domain-typed methods (no
proto types in signatures).

### adapter-shape

Implement the adapter in `internal/infra/grpc/<service>grpc/` wrapping the generated client; per
method: map domain to proto, call the client, map proto to domain, wrap errors. Keep mapping in a
small pure `mappers.go`.

### server-thin-shell

Serving: handler in `internal/transport/grpc/<service>server/` embeds the generated
`Unimplemented...Server`, takes the use case, and is a thin shell: parse proto -> call use case ->
map entities to proto response.

### logic-in-use-case

Business logic and invariants stay in the use case; do not rely on `protoc-gen-validate` alone.

### di-singleton

DI: register the gRPC client connection as a singleton; the adapter as a singleton (or factory if
request-scoped). The use case depends only on the port.

### map-errors-to-codes

Map every RPC error to a `codes.*` value from the catalog above, not a bare `codes.Unknown`/
`codes.Internal` for everything.

### panic-recovery-interceptor

Register a panic-recovery unary/stream interceptor on the server as a named exception to the
general no-`recover()` rule (see [[errors]], [[concurrency]]): recover, log with `debug.Stack()`
(the `bootstrap/scheduler.go` template), return `codes.Internal`, and let the request die alone -
grpc-go does not recover handler panics itself.

### outbound-deadline

Every outbound gRPC client call carries a deadline (`context.WithTimeout`/an inbound deadline
propagated via the context); never call with an undeadlined context.

### reflection-non-prod

Reflection (`reflection.Register`) is enabled only in non-production builds/environments; it is
disabled in production.

### no-unknown-code

A handler or an interceptor MUST NOT return `codes.Unknown`: map each domain error to a specific
code from the catalog above (an unmapped one is `Internal`), so a caller can tell a retryable
failure from a permanent one. The `grpc-unknown-code` analyzer flags a `codes.Unknown` that produces a code (a call
argument, a return operand, an assignment or a composite-literal value), through any import
alias; a comparison, a `case` clause and a `_test.go` file are not flagged.

## Catalog

| Code | When |
|---|---|
| `InvalidArgument` | request fails validation (malformed/missing/out-of-range field). |
| `NotFound` | the referenced resource does not exist. |
| `AlreadyExists` | a create collides with an existing unique resource. |
| `PermissionDenied` | the caller is authenticated but lacks the permission. |
| `Unauthenticated` | the caller has no/invalid credentials. |
| `FailedPrecondition` | the system is not in a state the request requires (retrying the same request will not help). |
| `ResourceExhausted` | rate limit or quota exceeded. |
| `Unavailable` | transient failure, retryable; e.g. a dependency is down. |
| `Internal` | an invariant was violated / an unexpected server-side error. |
| `DeadlineExceeded` | the call did not complete before its deadline. |

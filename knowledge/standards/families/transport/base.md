---
family: transport
languages: [go]
---

# Transport-agnostic use cases family

## Applies to

Applies to: use cases and transport handlers.

## Clauses

### use-case-imports-no-transport

The use case's `Input` struct, the use case, and its `Output`/entities import no `net/http`,
`google.golang.org/grpc`, proto package, or web framework.

- Forbidden: Importing `net/http`/grpc/proto/web-framework inside the domain.

- Forbidden: Returning raw generated row types / proto / `*sql.Rows` from a use case.

- Forbidden: A use case that can only be called from one transport.

- Check: No `net/http`/grpc/proto/web-framework import inside `internal/domain/`.

### handler-shape

Handler shape is strictly: parse request to validate wire format (required fields, max length)
-> call `uc.Execute(ctx, input)` -> map entities to a response DTO -> write status/body. No
business rules, SQL, or domain invariants in the handler.

- Forbidden: Business rules, permission checks, or domain validation in a handler.

- Check: Handler only parses, calls the use case, maps, and responds.

### handler-use-case-separation

The handler knows nothing about DB rows or domain validation; the use case knows nothing about
HTTP status, JSON, or gRPC status. Domain errors flow out as the domain-error type and middleware
maps them (see [[errors]]).

- Check: Domain errors flow out as the domain-error type; no status codes written from the use case.

### wire-format-validation

Wire-format validation happens at the boundary; business invariants are enforced in the use case.

- Check: Wire-format validation at the boundary; business invariants in the use case.

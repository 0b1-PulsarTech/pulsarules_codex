---
family: interop
languages: [go]
---

# Cross-module interop via facades family

## Applies to

Applies to: cross-feature and cross-module calls.

## Clauses

### calls-through-facade

Any call crossing a module boundary (packages not in the same feature directory) goes through a
facade interface declared in the **consuming** package, with the smallest method set the consumer
needs.

- Forbidden: A use case importing another use case's package directly to call it.

- Forbidden: A facade exposing more methods than the consuming port declares.

- Forbidden: Circular facade dependencies; feature packages importing each other directly.

- Check: Cross-module calls go through a consumer-declared facade port.

- Check: Consumer imports nothing from the provider's internals.

### facade-struct-placement

Implement the facade struct in `internal/domain/interop/facades/<feature>facade/` (app) or
`libs/<name>/interop/facades/` (lib), wrapping the provider's use case. The consumer imports
nothing from the provider's internals; the provider is unaware of the consumer.

- Check: Facade struct lives in `interop/facades/`; registered as a singleton.

### facade-registered-singleton

Register the facade as a singleton; the injector resolves the consumer's port to it structurally
(`DuckTypeElements: true`).

### mock-the-port

Tests mock the port interface (declared in the consumer package), not the facade struct; generate
the mock with `mockgen` to `_mock_test.go` in the same package (see [[testing]]).

- Forbidden: Mocking the facade struct instead of the consumer-declared port.

- Check: Tests mock the port interface, not the facade.

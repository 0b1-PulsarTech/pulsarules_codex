---
family: usecase-layout
languages: [go]
---

# Use-case layout family

## Applies to

Applies to: a use-case package in a Go service.

## Clauses

### no-global-state

Keep the use case free of package-level state and globals, and never use the injector inside it.

### pure-use-case

Keep the use case pure: gate permissions at the call site via the access gate, never inside it.
Keep an `associatedUser`/principal field only if the use case reads it for identity or audit.
Map infra errors to the domain-error type.

### consumer-ports

Hold consumer-declared ports in the `UseCase`, with a small `Repository` interface declared in the use-case package.

### handlers-through-use-case

Route handlers to the repository through the use case, never calling the repository from a handler.

### domain-types-only

Return domain types from use-case methods and public signatures, never infra types (generated rows, proto, transport DTOs).

### facade-between-use-cases

Call another use case through a facade port, never by importing its package.

### typed-input-per-action

Put one action per file, taking a typed `Input` struct, never positional arguments, and returning entity + error.

### decisions-in-use-case

Keep business decisions in the use case, never in the repository, its SQL or an adapter.

### factory-and-mock

Register the constructor as `Factory[UseCase]` and add a `mockgen` directive.

## Outputs

- A factory constructor; a `mockgen` directive and a colocated `usecase_test.go`.

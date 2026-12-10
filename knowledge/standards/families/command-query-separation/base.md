---
family: command-query-separation
languages: [any]
---

# Command-query separation family

## Applies to

Applies to: designing a function's/method's return contract, in any language. In a Go project this
reinforces [[errors]] (return `(T, error)` last, sentinels compared by identity via `errors.Is`/
`errors.As`) and [[effective-go]].

## Clauses

### command-mutates-state

A command (it mutates state) returns only an error outcome, or the error plus the created/updated
value when the caller needs it back. Failure is an error value, never a sentinel int/bool status.

- Forbidden: Returning a status/result code or a bool the caller branches on instead of an error value.

- Check: Commands return only an error outcome (or the value plus the error); no status/bool codes.

### query-returns-value

A query (it returns a value) is side-effect-free: calling it twice changes nothing observable; it
does not mutate the receiver, write to a store, or emit an event.

- Forbidden: A query with an observable side effect (mutation, write, event).

- Check: Queries are side-effect-free and idempotent to call.

### callers-branch-failure

Callers branch on failure by comparing the error's identity or type against a sentinel or the
domain-error contract (see [[errors]]), never on a returned status code or a magic return value
(`-1`, `0`, `""`).

- Forbidden: A magic return sentinel (`-1`/`0`/`""`) standing in for an error.

- Check: Callers branch on the error's identity/type, not on a status code or magic value.

### do-not-blend

Do not blend the two: a method that both mutates and returns a queried value the caller reads for
control flow should be split into a command and a query.

- Forbidden: One method that mutates state and returns a value consumed for control flow.

- Check: No single method mixes a state mutation with a control-flow query result.

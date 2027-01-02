---
id: errors
target: rules/domain/errors.md
name: Errors
description: Sentinel errors, %w wrapping across boundaries, a domain-error contract for transport status mapping; never pkg/errors, never string-matching.
tags:
    - go
    - errors
dependencies:
    - logging
linters:
    - errcheck
    - wrapcheck
    - staticcheck
    - forbidigo
    - exhaustive
analyzers:
    - empty-wrap
    - error-message-shape
    - error-text-match
    - swallowed-error
    - unchecked-value
    - golangci-lint
enforced_by:
    "caller-checks": [unchecked-value]
    "match-by-kind": [error-text-match]
    "wrap-adds-context": [empty-wrap]
---

# Errors

> Sentinel errors, `%w` wrapping across boundaries, a domain-error contract for transport status
> mapping; never `pkg/errors`, never string-matching.

## Words

- rule: errors
- result: `(T, error)`, the error last
- result_short: `(T, error)`
- named: a result struct
- raises: panics
- raising: A `panic`
- unset: `nil`
- set: non-`nil`
- both: A `(nil, nil)`-style soft failure
- check: `if err != nil` after the call
- raise_noun: `panic`
- where: in `cmd/<app>/main.go` boot paths
- forbid_raise: `panic` in libraries
- check_raise: No `panic` in libraries.
- unit: package
- wrap: `fmt.Errorf("action: %w", err)`
- verbs: `get`, `insert`, `publish`
- wrapped_with: with `%w`
- match: `errors.Is` on an exported sentinel, `errors.As` for a type
- error_type: the domain-error type
- status_how: Map it with `errors.AsType[statusCoder](err)` (`statusCoder` embeds `error`), not `errors.As` plus a type switch.
- transport: an HTTP/gRPC
- join: `errors.Join`
- stdlib: `fmt.Errorf` + `errors.New` + `errors.Join`
- banned: `github.com/pkg/errors`
- field: structured `slog` attributes

## Applies to

Override: Applies to: any function that returns an error. Canonical reference: a domain-error type carrying `Code()`/`StatusCode()`/`DetailMsg()`/`Unwrap()` (source repos name it `apperr`).
Why: Go's preamble names the domain-error contract, not a delivery shape; `(T, error)` is the language convention.

## When

- A function returns an error.
- Forwarding an error across a package boundary.
- Defining a sentinel error callers branch on.
- Creating a domain error that maps to an HTTP/gRPC status code.
- Writing a wrapped-error message that will be logged or displayed.
- Adding transport-level panic-recovery middleware/interceptor.

## Clauses

### result-form

### named-option

N/A: Go's multiple return values have no named-tuple spelling, so `(T, error)` is the one shape and `errors.result_form` does not apply.

### one-side-set

### caller-checks

Fact: `errcheck` reports a dropped result; `unchecked-value` reports a value used before its error.

### catch-at-boundary

N/A: Go APIs return `error` values and nothing throws; a `panic` from a dependency is a bug, recovered only at the sites named by [[errors#raise-only-boot]].

### no-silent-swallow

### raise-only-boot

Fact: The `exhaustive` linter checks closed-set `switch`es, so they need no `panic` arm.

Forbidden: `recover()` outside a worker-supervisor boundary or transport panic-recovery
middleware/interceptor (see [[concurrency]], [[rest-adapter]], [[grpc]]).

Check: `recover()` stays at those two sites.

### wrap-with-cause

Fact: A custom error type that wraps another MUST implement `Unwrap() error`.

Check: Wrapping error types implement `Unwrap()`.

### wrap-adds-context

Fact: `fmt.Errorf("%w", err)` exists only to quiet `wrapcheck`; list the domain error constructors (`apperr.New*`) in its `ignore-sigs` or `ignore-package-globs`, then return the constructor's error directly.
The `empty-wrap` analyzer reports a format that is only the wrap verb.

### match-by-kind

### closed-error-type

Override: For HTTP/gRPC, return the domain-error type (`apperr.NotFound`, `apperr.Forbidden`, `apperr.Conflict`, `apperr.BadRequest`, `apperr.InternalError`) carrying a status.
Why: Go names its one domain-error type and its constructors; the base states a closed set and a change of delivery, and Go has no thrown form to change.

### status-at-transport

Fact: Gate exception: `errors.Is` first, mapping `access.ErrUnauthenticated` to 401 and `access.ErrForbidden` to 403 (gRPC `Unauthenticated`/`PermissionDenied`).

Check: Status mapping uses `errors.AsType[statusCoder]`.

### join-multiple

### standard-error-only

### message-shape

### log-once

## Variant: named

N/A: Go has one result form, `(T, error)`; see [[errors#named-option]].

---
id: minimalism
name: Code minimalism (function scope)
description: The necessity -> stdlib -> platform -> existing-dep -> one-line -> implement decision ladder at function scope; never architecture; never trims validation/error-handling/security/observability or mandated patterns. Language-neutral; see minimalism-go for the Go tooling instantiation.
tags:
    - minimalism
analyzers:
    - simplification-path
    - single-use-declaration
    - forbidden-call
    - house-function
    - unused-export
    - same-sides
    - unreachable-code
    - mirrored-if
enforced_by:
    "prefer-deletion": [forbidden-call]
    "single-use-declaration": [single-use-declaration]
    "search-before-writing": [house-function]
    "delete-dead-code": [unused-export, same-sides, unreachable-code]
    "no-mirrored-branches": [mirrored-if]
target: rules/style/minimalism.md
---

# Code minimalism (function scope)

> Write the minimum that works inside a function/package: a necessity -> stdlib -> platform ->
> existing-dep -> one-line -> implement decision ladder. Scope is function/implementation only -
> never architecture. It never justifies skipping a facade/outbox/transaction/DI or collapsing
> packages, and never cuts validation/error-handling/security/observability.

## When

- Writing or editing any function/method body.
- About to add a new abstraction, interface, option struct, generic, or helper.
- About to add a third-party dependency.
- Reviewing a diff for bloat / over-engineering / speculative generality.

## Clauses

### understand-before-fixing

### walk-decision-ladder

### search-before-writing

### fix-the-root-cause

### no-speculative-abstraction

### no-redundant-dependency

### prefer-deletion

### mark-deliberate-corners

### keep-hard-guardrails

### scope-guard

### leave-a-check

### delete-dead-code

### no-mirrored-branches

### single-use-declaration

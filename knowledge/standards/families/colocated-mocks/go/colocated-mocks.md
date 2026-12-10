---
id: colocated-mocks
name: Colocated mocks
description: Mocks live in the same package as the interface, in <source>_mock_test.go; generated with mockgen; hand-rolled only for <= 2 methods; dumb data + bare returns.
tags:
    - go
    - testing
dependencies:
    - testing
target: patterns/testing/colocated-mocks.md
---

# Colocated mocks

> Mocks live in the same Go package as the interface they implement, in `<source>_mock_test.go`.
> The `_test.go` suffix makes them test-only. One mock file per source file. Generated with
> `mockgen`; hand-rolled only for <= 2 methods. Mocks are dumb data + bare returns - no logic.

## Applies to

## When

- Mocking a dependency for an isolated unit test.
- Adding a `//go:generate mockgen` directive.

## Clauses

### colocate-mock-file

### generate-or-hand-roll

### dumb-mocks

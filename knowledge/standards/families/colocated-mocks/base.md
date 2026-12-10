---
family: colocated-mocks
languages: [go]
---

# Colocated mocks family

## Applies to

Reference tools: `go.uber.org/mock` (mockgen).

## Clauses

### colocate-mock-file

Colocate a mock as `<source>_mock_test.go` in the interface's package, one file per source file, never in a separate `mocks/` package or under a `testing/` build tag.

### generate-or-hand-roll

Generate the mock with a `mockgen` directive, or hand-roll it for at most 2 methods.

### dumb-mocks

Keep a mock to dumb data and bare returns, with no logic (a mock that needs an `if` means the test tests the mock) and no production third-party deps.

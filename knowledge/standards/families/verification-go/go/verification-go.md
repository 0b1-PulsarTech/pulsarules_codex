---
id: verification-go
name: Verification before done - Go command gate
description: The Go project's concrete definition-of-done gate - go build, go vet, go test -race, gofmt -l, and the project linter - instantiating the neutral verification-before-done contract.
tags:
    - go
    - process
target: rules/process/verification-go.md
---

# Verification before done - Go command gate

> A Go project's release-candidate gate is `go build ./...`, `go vet ./...`, `go test -race ./...`,
> `gofmt -l` clean, and the project linter (`task lint` / `golangci-lint run`). Per slice, run only
> the quick check from [[verification]] (build, vet, touched packages' tests). This is the Go
> instantiation of that neutral contract; run both together.

## When

- About to report a task complete in a Go project, or cutting the release candidate.
- Claiming a Go change is fixed, passing, or working.

## Clauses

### build-and-vet-clean

### race-on-release-candidate

### gofmt-and-lint-clean

---
id: verification-go
name: Verification before done - Go command gate
description: The Go project's concrete definition-of-done gate - go build, go vet, go test -race, gofmt -l, and the project linter - instantiating the neutral verification-before-done contract.
tags:
    - go
    - process
---

# Verification before done - Go command gate

> A Go project's release-candidate gate is `go build ./...`, `go vet ./...`, `go test -race ./...`,
> `gofmt -l` clean, and the project linter (`task lint` / `golangci-lint run`). Per slice, run only
> the quick check from [[verification]] (build, vet, touched packages' tests). This is the Go
> instantiation of that neutral contract; run both together.

Applies to: finishing any change in a Go project, before reporting it done.

{{define "when"}}
- About to report a task complete in a Go project, or cutting the release candidate.
- Claiming a Go change is fixed, passing, or working.
{{end}}

{{define "must"}}
1. Run `go build ./...` and `go vet ./...` clean before declaring done. The final gate compiles
   every build tag in use (for example `go vet -tags integration ./...`) and runs `go build ./...`,
   so a tagged file never ships unbuilt.
2. On the release candidate, run `go test -race ./...`; the race detector stays on, never silenced or skipped to get a pass.
3. On the release candidate, run `gofmt -l` and confirm it lists no files; run the project linter (`task lint` /
   `golangci-lint run`) clean.
{{end}}

{{define "forbidden"}}
- Reporting complete while `go build`, `go vet`, `go test -race`, `gofmt -l`, or the linter is red on
  the release candidate (a slice commit needs only the quick check in `[[verification]]`).
- A final gate that skips a build tag the tree uses.
- Silencing or skipping `-race` to get a green test run.
{{end}}

{{define "validation"}}
- [ ] `go build ./...` and `go vet ./...` are clean, including under every build tag in use.
- [ ] `go test -race ./...` is green with the race detector on.
- [ ] `gofmt -l` lists no files; the project linter is clean.
{{end}}

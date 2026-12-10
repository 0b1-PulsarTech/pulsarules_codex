---
family: verification-go
languages: [go]
---

# Verification before done - Go command gate family

## Applies to

Applies to: finishing any change in a Go project, before reporting it done.

## Clauses

### build-and-vet-clean

Run `go build ./...` and `go vet ./...` clean before declaring done. The final gate compiles
every build tag in use (for example `go vet -tags integration ./...`) and runs `go build ./...`,
so a tagged file never ships unbuilt.

- Check: `go build ./...` and `go vet ./...` are clean, including under every build tag in use.

- Forbidden: A final gate that skips a build tag the tree uses.

### race-on-release-candidate

On the release candidate, run `go test -race ./...`; the race detector stays on, never silenced or skipped to get a pass.

- Forbidden: Reporting complete while `go build`, `go vet`, `go test -race`, `gofmt -l`, or the linter is red on
  the release candidate (a slice commit needs only the quick check in `[[verification]]`).

- Forbidden: Silencing or skipping `-race` to get a green test run.

- Check: `go test -race ./...` is green with the race detector on.

### gofmt-and-lint-clean

On the release candidate, run `gofmt -l` and confirm it lists no files; run the project linter (`task lint` /
`golangci-lint run`) clean.

- Check: `gofmt -l` lists no files; the project linter is clean.

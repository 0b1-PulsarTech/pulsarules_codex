# Replace a merge script with the gate

A repository that merged with a script (rebase, vet each commit, race tests, lint, governance, a
leak scan, `--no-ff`) declares the same checks in its private file, `<git-common-dir>/pulsarules.yaml`.
The file is yours and is never committed. This sample is for a Go repository with build tags:

```yaml
version: 1
gate:
  target: main
  parallel: 4
  memory_max: 8G
  flake_reruns: 1
  leak: required
  governance:
    fail_on: info
    require_tools: true
  steps:
    - id: go-vet
      kind: build
      run: [go, vet, ./...]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,grammar_subset_rust,gotreesitter_no_copyleft"]
    - id: go-test
      kind: test
      run: [go, test, -race, -count=1, -p, "4", -json, ./...]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,grammar_subset_rust,gotreesitter_no_copyleft"]
      decoder: go-test-json
    - id: golangci-lint
      kind: lint
      run: [golangci-lint, run, --allow-parallel-runners, ./...]
    - id: validate
      kind: validate
      run: [go, run, ./cmd/pulsarules_cli, validate]
      env: ["GOFLAGS=-tags=grammar_subset,grammar_subset_python,grammar_subset_rust,gotreesitter_no_copyleft"]
  merge:
    message: ":volcano: Merge branch '{branch}'"
analyzers:
  history-leak:
    params:
      private_terms: [acme]
      detect: [home-path, ipv4]
      detect_exempt:
        - "**/testdata/**"
        - internal/analyzer/commit/historyleak/detect_test.go
        - internal/analyzer/commit/historyleak/detect_analyze_test.go
```

- `fail_on: info` makes any governance finding fail, as "no findings" did.
- `detect` turns on the home-path and IPv4 detectors; `detect_exempt` lists the files whose
  fixtures name such paths on purpose. Put real terms in `private_terms` of that same file.
- With `-p 4` the race tests run four packages at once; the step is killed past `gate.timeout`.
- The `go-vet` build step runs once on the branch tip, not once per commit.
- Run `go run -tags ... ./cmd/pulsarules_cli gate` and `... merge BRANCH` to judge a branch with its
  own code; a stale installed binary would judge it with the old analyzers.

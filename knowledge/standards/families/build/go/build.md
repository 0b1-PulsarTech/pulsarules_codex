---
id: build
name: Build & tooling
description: CGO-free default build; Taskfile entrypoints for fmt/lint/test/gen; reproducible codegen; container images pinned by digest; no go run for daemons.
references:
    - golangci-lint
    - taskfile
    - govulncheck
tags:
    - go
    - build
dependencies:
    - code-placement
analyzers:
    - go-mod-version
    - go-mod-sibling-replace
    - nolint-reason
    - suppression-expiry
    - build-tag-coverage
    - git-init-without-branch
enforced_by:
    "workspace-replace": [go-mod-sibling-replace]
    "enforced-by-analyzer": [nolint-reason]
    "go-mod-minor-version": [go-mod-version]
    "build-tag-coverage": [build-tag-coverage]
    "git-init-explicit-branch": [git-init-without-branch]
linters:
    - golangci-lint
    - govulncheck
target: rules/infra/build.md
---

# Build & tooling

> CGO-free default build; build tags for opt-in features; Taskfile entrypoints for fmt/lint/test/
> gen; code generation (sqlc, Atlas, mockgen, seed) is explicit and reproducible; container base
> images pinned by digest; no `go run` to launch daemons; no `curl | sh` build-time downloads.

## When

- Adding or changing a Taskfile target, linter config, or build tag.
- Running code generation (sqlc, Atlas, mockgen, seed).
- Building a binary or container image.
- Adding a tool dependency.

## Clauses

### cgo-free-default

### taskfile-single-entrypoint

### build-tags

### codegen-reproducible

### one-golangci-config

### workspace-replace

### container-images

### tool-deps-in-tools-module

### enforced-by-analyzer

### go-mod-minor-version

### build-tag-coverage

### git-init-explicit-branch

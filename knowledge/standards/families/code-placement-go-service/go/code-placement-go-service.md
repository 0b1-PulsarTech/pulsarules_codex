---
id: code-placement-go-service
name: Code placement - single-service Go repo
description: The go-service layout add-on for a repo with ONE deployable - thin cmd, root internal/ layers, database/ with atlas and sqlc, a tools/ module with golangci and depguard from the first commit, Taskfile default/ci gates with gen:verify, and commit sizing. Adds database, api and test to the base top-level set.
tags:
    - go
    - layout
    - service
linters:
    - depguard
analyzers:
    - arch-boundary
    - import-cycle
    - package-file-count
target: rules/architecture/code-placement-go-service.md
---

# Code placement - single-service Go repo

> The `go-service` layout: a repository that is a single-deployable service. It adds `database/`,
> `api/` and `test/` to the base top-level set of [[code-placement-go]] and fixes the root
> `internal/` shape, the tooling module and the CI gates. A multi-module repo uses the monorepo or
> inner-modules layouts instead.

## When

- Bootstrapping a new service repository or its first commit.
- Adding a top-level directory, a package under `internal/`, or a public client.
- Wiring golangci, depguard, the Taskfile, codegen or the test environment.
- Deciding where a package goes in a single-service repo.

## Clauses

### precedence-over-app-layout

### tree-created-on-first-file

### internal-holds-non-api

### domain-imports-inward

### depguard-from-first-commit

### database-folder

### public-client-never-imports-internal

### tools-module

### taskfile-gates

### gen-verify

### tests-colocated-real-db

### commit-sizing

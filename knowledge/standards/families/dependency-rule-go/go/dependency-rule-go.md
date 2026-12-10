---
id: dependency-rule-go
name: The Dependency Rule - Go package denylist
description: The Go instantiation of the Dependency Rule - internal/domain/{entities,usecases} imports no database/sql, SQL driver, ORM/ent runtime, net/http, grpc, or proto package; depguard enforces the denylist; the composition root is cmd/<app>.
tags:
    - go
    - architecture
    - layout
linters:
    - depguard
analyzers:
    - arch-boundary
target: rules/architecture/dependency-rule-go.md
---

# The Dependency Rule - Go package denylist

> In this repo's Go layout, `internal/domain/{entities,usecases}` imports no `database/sql`, SQL
> driver, ORM/ent runtime, `net/http`, `google.golang.org/grpc`, proto package, or web framework;
> `depguard` enforces the denylist; the concrete detail is wired at `cmd/<app>`. This is the Go
> package-level instantiation of [[dependency-rule]]'s inward-only principle.

## When

- Adding an import to a domain (`entities`/`usecases`) package.
- Configuring or reviewing the `depguard` denylist.
- Reviewing a diff for an inward-pointing dependency violation in Go.

## Clauses

### domain-imports-no-infra

### depguard-encodes-domain

### pick-concrete-detail

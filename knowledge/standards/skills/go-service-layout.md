---
id: go-service-layout
name: Go service layout
---

Go service layout governs a repository with a single deployable service: the thin `cmd/`, the root
`internal/{bootstrap,domain,infra,transport}` layers, `database/` with atlas and sqlc, a `pkg/`
public client, the `tools/` module with golangci and depguard, and the Taskfile gates. Reach for it
when bootstrapping a new service repo, adding a top-level directory, wiring lint or the Taskfile, or
deciding where a package goes in such a repo. Load it alongside code-placement and build, which it
specializes for one deployable; a multi-module repo uses the monorepo or inner-modules layouts
instead.

The rules below are the composed go-service-layout rule.

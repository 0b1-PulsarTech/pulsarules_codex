---
id: ts-placement
target: rules/architecture/ts-placement.md
name: Code placement - TypeScript workspace
go_counterpart: code-placement-go
description: A TypeScript workspace of packages under packages/<name>/, each exposing one public entry src/index.ts through the package.json exports map with everything else an implementation detail, an executable in its own bin/, and a business capability keeping one name across every package and transport it touches. The TypeScript concrete instantiation of code-placement.
tags:
    - typescript
    - layout
---

# Code placement - TypeScript workspace

> A package workspace: each member is `packages/<name>/` with one public entry `src/index.ts` named
> in its `exports` map, everything else under `src/`; an executable lives in the package's `bin/`;
> a capability keeps one name across packages and transports.

## Words

- scope: a TypeScript, JavaScript or SvelteKit project organised as a workspace of one or more packages under `packages/`; a single SvelteKit app reads `src/lib/` as its one package
- lang: TypeScript
- counterpart: [[code-placement-go]]'s `cmd/`, `internal/`, `pkg/` map; see [[dart-placement]] for the Dart one
- test: [[ts-testing]]
- style: ts-style
- base_dirs: `packages/`, `src/` (a single-app project), `build/`, `tools/` and `docs/`
- exe: at that package's own `bin/<tool>.ts`, declared in `package.json` `bin`
- wires: the package's public API
- build_holds: Dockerfiles and entrypoints
- tools: lint config, codegen
- surface: exactly one public entry, `src/index.ts`, named in `package.json` `exports`, with an explicit `export { Invoice } from "./invoice/invoice"` line for what it publishes
- enforced: which the `exports` map enforces where Go's compiler enforces `internal/`, because the resolver refuses any subpath it does not list
- private: `src/...` path or reach past its entry
- member: `packages/<name>/`, listed in the root `workspaces` field, with its own `package.json`; a sibling dependency is declared with the workspace protocol (`"@acme/billing": "workspace:*"`), never a registry version range
- member_check: under `packages/<name>/`, listed in `workspaces`, linked with `workspace:*`
- unit: directory
- files: source files
- cap_unit: directory
- cap_path: every package's `src/<capability>/` it touches
- route: route
- dep_check: the project's import-boundary lint (`no-restricted-paths`)
- factory: factory function
- concrete: the concrete class

## Applies to

## When

- Creating a new package inside a TypeScript workspace.
- Deciding whether a new file belongs in a package's public entry or its internals.
- Adding to or reviewing a package's `exports` map or its entry file.
- Adding an executable (a relay, a codegen tool) to a package.
- Naming a business-capability directory shared across packages or transports.

## Clauses

### top-level-dirs

### executable-entry

Forbidden: An executable's top-level code under `src/` instead of `bin/`; a library that starts a server or runs a migration.

Check: An executable lives under `bin/`; a library starts nothing.

### build-tools-dirs

Forbidden: Schema, migrations or codegen under `build/`; a tool under `tools/` imported at runtime.

### schema-location

### app-tree

Override: In a SvelteKit app, `src/lib/` is the package and `$lib` its entry alias; code that must stay server-side lives under `src/lib/server/`, which the framework refuses to bundle into the client, and `src/routes/` is the composition root that wires `$lib` together, the role Go's `cmd/<binary>` plays.
A route reads `load()` data and navigates; domain code never does.
Why: the SvelteKit tree is the one framework-fixed app tree, so the base sentence only names it.

Forbidden: Server-only code outside `src/lib/server/` in a SvelteKit app; `load()` data read below the route.

Check: Server-only SvelteKit code lives under `src/lib/server/`.

### public-surface

Fact: A second entry is justified only for a genuinely separate boundary the first would force on every consumer (a server-only surface split into its own subpath), never as a second dumping ground.

Forbidden: An import of another package's `src/...` path, or a package with no `exports` map forcing every consumer to deep-import.

Check: Each package publishes from one `src/index.ts` through its `exports` map; no cross-package `src/...` import.

### workspace-member

Forbidden: A cross-package dependency pinned as a registry version range instead of `workspace:*`.

### file-cap

Fact: This is the `package-file-count` rule of [[code-placement-go]].

### capability-name

### dependency-direction

### repo-constructor

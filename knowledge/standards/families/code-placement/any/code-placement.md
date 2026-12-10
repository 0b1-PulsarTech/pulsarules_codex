---
id: code-placement
name: Code placement
description: One-way dependency direction between a deployable and the libraries it uses; non-API code kept unreachable from outside the boundary that owns it; a package/directory named for the business capability, never the technical layer; a deployable's entry point kept separate from its library code. Language-neutral; see code-placement-go, code-placement-monorepo, code-placement-inner-modules, and dart-placement for the concrete directory maps.
tags:
    - architecture
    - layout
analyzers:
    - arch-boundary
    - import-cycle
target: rules/architecture/code-placement.md
---

# Code placement

> Four invariants hold regardless of language or repo layout: a deployable may depend on a library,
> never the reverse, and no deployable depends on another; code that is not public API stays
> unreachable from outside the boundary that owns it; a package or directory is named for the
> business capability it serves, never the technical layer or framework; and a deployable's entry
> point stays separate from the library code it wires together.

## When

- Creating a new module, app, or lib.
- Deciding where a file or package belongs.
- Adding a cross-module dependency.
- Reviewing layout for a boundary violation, in any language.

## Clauses

### dependency-direction

### non-api-stays-internal

### name-for-capability

### deployable-entry-separate

### keep-directory-small

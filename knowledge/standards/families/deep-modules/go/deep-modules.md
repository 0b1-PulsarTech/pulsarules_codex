---
id: deep-modules
name: Deep modules
description: Design for depth - a lot of behavior behind a small interface at a real seam, testable through that interface. The deletion test, interface-as-test-surface, and one-adapter-is-hypothetical, mapped onto the house constructs (UseCase behind a Repository port, Facade marker, driver-named adapters, Engine/Pipeline).
tags:
    - architecture
    - go
dependencies:
    - module-boundaries
target: patterns/architecture/deep-modules.md
---

# Deep modules

> A deep module hides a lot of behavior behind a small interface at a clean seam; a shallow module's
> interface is nearly as complex as its body. Aim for depth: leverage for callers, locality for
> maintainers, testability through the seam. This is the vocabulary the `codebase-design` skill uses.

## Applies to

## When

- Designing or reshaping a module's interface (a UseCase, an Engine, a Pipeline, a repository).
- Deciding where a seam goes, or whether a seam is worth introducing at all.
- Judging whether an abstraction earns its keep before adding it.

## Clauses

### small-interface

### deletion-test

### interface-is-test-surface

### seam-needs-variation

### accept-dependencies

### use-the-glossary

### measure-depth-by-leverage

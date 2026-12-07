---
id: py-placement
target: rules/architecture/py-placement.md
name: Code placement - Python workspace
go_counterpart: code-placement-go
description: A Python workspace of packages under packages/<name>/src/<name>/, each exposing one public surface through its __init__.py and __all__ with everything else in underscore-prefixed modules, an executable in __main__.py wired from project.scripts, and a business capability keeping one name across every package and transport it touches. The Python concrete instantiation of code-placement.
tags:
    - python
    - layout
---

# Code placement - Python workspace

> A package workspace: each member is `packages/<name>/` with a `src/<name>/` layout and one public
> surface, `__init__.py` plus `__all__`, everything else in `_`-prefixed modules; an executable is
> the package's `__main__.py`; a capability keeps one name across packages and transports.

## Words

- scope: a Python project organised as a workspace of one or more packages under `packages/`; a single-package project reads its one `src/<name>/` the same way
- lang: Python
- counterpart: [[code-placement-go]]'s `cmd/`, `internal/`, `pkg/` map; see [[dart-placement]] and [[ts-placement]] for the others
- test: [[py-testing]]
- style: py-style
- base_dirs: `packages/`, `src/` (a single-package project), `build/`, `tools/` and `docs/`
- exe: at the package's own `__main__.py`, declared in `[project.scripts]`
- wires: the package's public API
- build_holds: Dockerfiles and entrypoints
- tools: lint config, codegen
- surface: one public surface: `<name>/__init__.py` imports exactly what the package publishes and lists it in `__all__`
- enforced: checked by the linter, as Python has no compiler for it: ruff `PLC2701` (private import) plus an import-linter contract, both at zero findings
- private: `_`-prefixed module or reach past its `__init__.py`
- member: `packages/<name>/`, listed in the root `pyproject.toml` workspace `members`, with its own `pyproject.toml` and a `src/<name>/` source tree; a sibling dependency is declared as a workspace source (`{ workspace = true }`), never a version range
- member_check: under `packages/<name>/` with a `src/<name>/` tree, listed in the workspace `members`, linked as a workspace source
- unit: package directory
- files: modules
- cap_unit: module
- cap_path: every package's `src/<name>/<capability>/` it touches
- route: route
- dep_check: an import-linter `layers` contract
- factory: factory function
- concrete: the concrete class

## Applies to

## When

- Creating a new package inside a Python workspace.
- Deciding whether a new module is public or an implementation detail.
- Adding to or reviewing a package's `__init__.py` and `__all__`.
- Adding an executable (a relay, a codegen tool) to a package.
- Naming a business-capability module shared across packages or transports.

## Clauses

### top-level-dirs

### executable-entry

Fact: A library never starts a server or runs a migration at import time.

Forbidden: An executable's top-level code in a library module instead of `__main__.py`; a library that starts a server or runs a migration at import time.

Check: An executable is `__main__.py` declared in `[project.scripts]`; a library starts nothing.

### build-tools-dirs

Forbidden: Schema, migrations or codegen under `build/`; a tool under `tools/` imported at runtime.

### schema-location

### app-tree

Override: Unless the active layout fixes the tree, a package's layout is `src/<name>/{bootstrap,domain,infra,transport}/<capability>/`; `bootstrap/` is the composition root.
Why: Go's `internal/` map, in Python's `src/<name>/` words.

### public-surface

Fact: Internals live in modules and subpackages whose names start with an underscore (`_invoice.py`, `_store/`).

Forbidden: An import of another package's `_`-prefixed module, or a package whose `__init__.py` publishes nothing, forcing every consumer to deep-import.

Check: Each package publishes from `__init__.py` with an `__all__`; internals are `_`-prefixed; ruff `PLC2701` reports no private import.

### workspace-member

Forbidden: A cross-package dependency pinned as a version range instead of a workspace source.

### file-cap

Fact: `__init__.py` and `conftest.py` are not counted. This is the `package-file-count` rule of [[code-placement-go]].

### capability-name

### dependency-direction

Fact: An import cycle is a defect, not a style choice.

Forbidden: An import cycle between modules.

### repo-constructor

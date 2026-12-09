---
id: imports
target: rules/style/imports.md
group: imports
name: Imports
description: Three-group import layout, std lib unaliased, proto aliased <service>v<n>.
tags:
    - go
    - style
linters:
    - goimports
    - gci
    - importas
    - depguard
analyzers:
    - import-groups
enforced_by:
    "three-blocks": [import-groups, formatter-drift]
---

# Imports

> Three-group import layout, std lib unaliased, proto aliased `<service>v<n>`.

## Words

- scope: every Go file's import block
- import_blocks: standard library, external (third-party), this module's own packages
- stdlib_unit: the standard library
- stdlib_unit_cap: The standard library is
- wildcard: a dot import

## Applies to

## When

- Writing or editing an import block.
- Aliasing a proto/external package.
- Reviewing import hygiene.

## Clauses

### three-blocks

Fact: `goimports` orders within blocks, which keeps the list deterministic.

### proto-alias

### import-hygiene

Check: No unused imports; no dot imports in production code; the standard library is unaliased.

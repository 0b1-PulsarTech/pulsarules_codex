---
id: template-engine
name: Template engine (variable registry)
description: A variable registry built from stored VariableDef rows; lazy Resolver lookups; render via text/template with missingkey=error; hidden variables resolved separately; per-target adapters for positional external formats.
tags:
    - go
    - engine
target: patterns/domain/template-engine.md
---

# Template engine (variable registry)

> A variable registry built from stored `VariableDef` rows (names are author-chosen data, never
> hardcoded enums); lazy `Resolver` lookups; render via `text/template` with `missingkey=error`;
> hidden/metadata variables resolved separately and never inlined into the visible body. The engine
> is a library; the targets (system render vs a positional/structured external format) are
> per-target adapters.

## Applies to

## When

- Building user-defined template authoring/rendering.
- Rendering text from a variable registry (notifications, drafts, composed bodies).
- Compiling a template to a positional external format (e.g. an HSM with numbered slots).

## Clauses

### variables-as-data

### engine-from-defs

### missing-key-error

### hidden-variables-separate

### positional-targets

### validate-save-render-send

### engine-per-use

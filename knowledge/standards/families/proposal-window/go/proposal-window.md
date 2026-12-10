---
id: proposal-window
name: Proposal window (bounded numeric value)
description: A Window (min/max/step/currency) that Validate/Clamp/Steps a value; money as minor-unit int64; rigid Proposal/Suggestion structs; versioned windows; append-only sent records renegotiated as revisions.
tags:
    - go
    - engine
composes:
    - template-engine
target: patterns/domain/proposal-window.md
---

# Proposal window (bounded numeric value)

> A `Window` (min/max/step/currency) built from a stored template row that `Validate`/`Clamp`/`Steps`
> a value; money as minor-unit `int64` (never float); rigid `Proposal`/`Suggestion` structs (never
> re-parsed free text, never auto-applied); versioned windows (template_id+version+supersedes_id,
> edit-in-place only if unreferenced, pinned per record); append-only sent records renegotiated as
> revisions in a `root_id` thread.

## Applies to

## When

- Validating a bounded numeric value against a template's bounds.
- Clamping an AI-suggested value to policy.
- Generating UI step selectors for numeric values.
- Building a rigid `Proposal`/`Suggestion` AI output.
- Versioning a template and tracking renegotiation as revisions.

## Clauses

### validated-window

### clamp-and-steps

### minor-unit-money

### rigid-proposal

### versioned-windows

### append-only-revisions

### windows-from-stored-rows

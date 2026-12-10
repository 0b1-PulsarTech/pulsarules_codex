---
id: atomic-design
name: Atomic design for Svelte
go_counterpart: none
go_counterpart_reason: Svelte component levels and route load() have no Go package equivalent.
description: Every component under web/src/lib/presentation/ belongs to exactly one level (atoms, molecules, organisms, templates) plus the route as the pages level; the route is the only level that reads data from load() and navigates; templates are layout-only with no state; files stay under the shared ~180-line cap.
tags:
    - svelte
    - architecture
target: rules/architecture/atomic-design.md
---

# Atomic design for Svelte

> Every component lives in `web/src/lib/presentation/` and belongs to exactly one level: atoms,
> molecules, organisms, or templates. The route (`src/routes/<slice>/`) is the fifth level, pages, and
> the only level that reads `data` from `load()` and decides navigation. Files stay under the shared ~180-line
> cap ([[source-files]]); split along the levels above that bound, not inside one file.

## When

- Creating a new `.svelte` component.
- Deciding which directory under `web/src/lib/presentation/` a component belongs in.
- An organism reaches for state, data, or navigation it should not own.
- A file under `presentation/` grows toward or past ~180 lines.

## Clauses

### classify-into-one-level

### smaller-level-first

### templates-hold-no-state

### route-owns-data-and-navigation

### file-size-cap

### one-component-per-file

### search-before-markup

### raw-elements-in-atoms

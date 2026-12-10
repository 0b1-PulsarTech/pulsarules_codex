---
id: raw-ui-element
name: Raw UI elements
go_counterpart: none
go_counterpart_reason: Raw HTML elements in Svelte markup have no Go equivalent.
description: A project that wraps raw HTML elements in atom components uses the atoms outside the atoms directory, never the raw element.
tags:
    - svelte
    - architecture
analyzers:
    - raw-ui-element
target: rules/architecture/raw-ui-element.md
---

# Raw UI elements

> Raw form and table elements are used in exactly one place: the atoms that wrap them. Everything
> else composes the atom, so styling, accessibility and behavior change in one file.

## When

- Writing markup in a molecule, organism, template or route.
- Reaching for `<button>`, `<input>`, `<select>` or `<table>` directly.
- A raw element is missing an atom and one has to be added.

## Clauses

### use-atoms-outside-atoms-dir

### keep-configured-elements

### name-atoms-directory

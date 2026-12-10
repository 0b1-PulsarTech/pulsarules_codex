---
id: svelte5-reactivity
name: Svelte 5 reactivity
go_counterpart: none
go_counterpart_reason: Svelte runes ($state, $derived, $effect) are a compiler feature Go lacks.
description: Svelte 5 runes used for what each is for - $derived computes, $effect only touches the outside world, $state.raw holds server-sized data replaced whole, keyed each with stable ids, expensive derivations split from fast-changing inputs, and per-item UI rendered only when opened.
tags:
    - svelte
    - architecture
analyzers:
    - each-without-key
    - effect-only-assign
target: rules/architecture/svelte5-reactivity.md
---

# Svelte 5 reactivity

> Each rune has one job. `$derived` computes, `$effect` reaches the outside world, `$state.raw` holds
> data that is replaced whole, and a list is keyed by a stable id. Reactive state that is derived by
> an effect, or a list that is rebuilt on every keystroke, is the usual source of slow screens.

## When

- Writing or editing a `<script>` that uses `$state`, `$derived`, `$effect` or `$props`.
- Rendering a list with `{#each}`.
- A component that receives server data and keeps a local editable copy of it.

## Clauses

### compute-with-derived

### effect-for-outside-world

### server-sized-state-raw

### key-each-by-id

### split-expensive-derivations

### stable-props-for-heavy-children

### render-heavy-ui-when-open

### untrack-only-to-seed

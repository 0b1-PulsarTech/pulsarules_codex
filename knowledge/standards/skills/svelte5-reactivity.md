---
id: svelte5-reactivity
name: Svelte 5 reactivity
---

Governs how Svelte 5 runes are used: `$derived` computes, `$effect` only touches the outside world
and cleans up, server-sized data lives in `$state.raw` and is replaced whole, every `{#each}` is
keyed by a stable id, expensive derivations are split from per-keystroke inputs, and heavy per-item UI
renders only while open. Reach for it whenever writing or editing a `<script>` with runes, or a
list. It composes with `atomic-design`.

The rules below are the composed svelte5-reactivity rule.

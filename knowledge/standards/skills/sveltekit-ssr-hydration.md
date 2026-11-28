---
id: sveltekit-ssr-hydration
name: SvelteKit server rendering and hydration
---

Governs the cost of a SvelteKit page: a load reruns only for what it reads, an enhanced action
invalidates only what it changed, `data` carries only what the browser renders, lists are paginated,
closed dialogs render nothing, independent reads run in parallel, and size budgets only go down.
Reach for it whenever writing a load, an action, an enhanced form, or a list or drag screen. It
composes with `svelte5-reactivity`, `atomic-design` and `l10n-svelte`.

The rules below are the composed sveltekit-ssr-hydration rule.

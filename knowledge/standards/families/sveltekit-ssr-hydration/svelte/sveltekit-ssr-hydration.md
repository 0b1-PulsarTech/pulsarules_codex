---
id: sveltekit-ssr-hydration
name: SvelteKit server rendering and hydration
go_counterpart: none
go_counterpart_reason: Hydration of server-rendered pages is a browser fact Go has no analogue for.
description: A SvelteKit load reruns only for what it reads, an enhanced action invalidates only what it changed, data carries only what the browser renders, lists are paginated, closed UI renders nothing, independent reads run in parallel, and page size budgets only go down.
tags:
    - svelte
    - architecture
target: rules/architecture/sveltekit-ssr-hydration.md
---

# SvelteKit server rendering and hydration

> The server renders the page and the browser hydrates it, so every byte in `data` is paid twice:
> once in the HTML, once in the hydration payload. Keep loads narrow, invalidate narrowly, and ship
> only what the browser draws.

## When

- Writing or editing a `+layout.server.ts`, `+page.server.ts` or `+page.ts` load.
- Writing a form action or an enhanced form, a drag or toggle screen, or a list screen.
- A page that feels slow to navigate, to submit, or to first render.

## Clauses

### load-reruns-on-reads

### action-invalidates-only-changes

### optimistic-screens

### data-carries-view-shape

### paginate-every-list

### closed-ui-renders-nothing

### independent-server-reads

### per-route-budget

### budgets-in-bytes

### fixture-change-budgets

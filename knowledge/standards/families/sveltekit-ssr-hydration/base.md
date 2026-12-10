---
family: sveltekit-ssr-hydration
languages: [svelte]
---

# SvelteKit server rendering and hydration family

## Applies to

Applies to: a SvelteKit app. Composes with [[svelte5-reactivity]] for the client side, [[atomic-design]]
for who owns `data`, and [[l10n-svelte]] for the root layout's `load()`.

## Clauses

### load-reruns-on-reads

A load reruns only when something it reads changes. Do not read `url`, `params` or `route` in a
load that does not need them; for chrome data in a layout, call `depends(key)` and refresh it with
`invalidate(key)` instead of reading `route.id`.

- Forbidden: Reading `url`, `params` or `route` in a load that does not use them.

- Check: Each load reads only the request values it needs; chrome data uses `depends` and `invalidate`.

### action-invalidates-only-changes

An enhanced action invalidates only what it changed: call `update({ invalidateAll: false })`, then
`invalidate(key)` for the data that moved. Use `invalidateAll` only for a global effect such as a
sign-out or a locale switch.

- Forbidden: `invalidateAll` after an action whose effect is local to one list or card.

- Check: Each enhanced action passes `invalidateAll: false` unless its effect is global.

### optimistic-screens

A drag or toggle screen applies the change locally first, sends one request, and rolls the local
change back when the server refuses it.

- Forbidden: Awaiting the server before a drag or toggle screen reflects the change.

- Check: Optimistic screens roll back on refusal.

### data-carries-view-shape

`data` carries only what the browser renders. Map server rows to the view shape on the server.

- Check: `data` holds view-shaped fields only and every list is paginated.

### paginate-every-list

Paginate every list: a load returns one page and a cursor, never the whole table.

- Forbidden: Returning whole rows, or a whole table, in `data`.

### closed-ui-renders-nothing

A closed dialog or menu renders nothing; the trigger is a link that works without JavaScript.

- Forbidden: A closed dialog or menu that renders its content, or a trigger with no link fallback.

- Check: Closed UI renders nothing and keeps a no-JS link.

### independent-server-reads

Independent server reads run in parallel with `Promise.all`, never one after another.

- Forbidden: Sequential `await` of independent server reads.

- Check: Independent reads use `Promise.all`.

### per-route-budget

Keep a per-route budget for HTML size and hydration payload size. Lower a budget only after
recording the failing before-value, and never raise one to make a build pass.

- Forbidden: Raising a size budget to pass a build.

- Check: A lowered budget records its failing before-value.

### budgets-in-bytes

Compare and record budgets in bytes, never in rounded kilobytes: a rounded value hides a
regression smaller than the rounding step.

- Forbidden: Comparing or recording a budget in rounded kilobytes.

### fixture-change-budgets

When a test fixture changes, first run the old fixture on the current build, raise only the
 routes that fail, and record the owner's decision for each raised route.

- Forbidden: Raising every route's budget after a fixture change instead of only the routes the old fixture
  fails on the current build.

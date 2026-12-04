---
id: sveltekit-ssr-hydration
name: SvelteKit server rendering and hydration
go_counterpart: none
go_counterpart_reason: Hydration of server-rendered pages is a browser fact Go has no analogue for.
description: A SvelteKit load reruns only for what it reads, an enhanced action invalidates only what it changed, data carries only what the browser renders, lists are paginated, closed UI renders nothing, independent reads run in parallel, and page size budgets only go down.
tags:
    - svelte
    - architecture
---

# SvelteKit server rendering and hydration

> The server renders the page and the browser hydrates it, so every byte in `data` is paid twice:
> once in the HTML, once in the hydration payload. Keep loads narrow, invalidate narrowly, and ship
> only what the browser draws.

Applies to: a SvelteKit app. Composes with [[svelte5-reactivity]] for the client side, [[atomic-design]]
for who owns `data`, and [[l10n-svelte]] for the root layout's `load()`.

{{define "when"}}
- Writing or editing a `+layout.server.ts`, `+page.server.ts` or `+page.ts` load.
- Writing a form action or an enhanced form, a drag or toggle screen, or a list screen.
- A page that feels slow to navigate, to submit, or to first render.
{{end}}

{{define "must"}}
1. A load reruns only when something it reads changes. Do not read `url`, `params` or `route` in a
   load that does not need them; for chrome data in a layout, call `depends(key)` and refresh it with
   `invalidate(key)` instead of reading `route.id`.
2. An enhanced action invalidates only what it changed: call `update({ invalidateAll: false })`, then
   `invalidate(key)` for the data that moved. Use `invalidateAll` only for a global effect such as a
   sign-out or a locale switch.
3. A drag or toggle screen applies the change locally first, sends one request, and rolls the local
   change back when the server refuses it.
4. `data` carries only what the browser renders. Map server rows to the view shape on the server.
5. Paginate every list: a load returns one page and a cursor, never the whole table.
6. A closed dialog or menu renders nothing; the trigger is a link that works without JavaScript.
7. Independent server reads run in parallel with `Promise.all`, never one after another.
8. Keep a per-route budget for HTML size and hydration payload size. Lower a budget only after
   recording the failing before-value, and never raise one to make a build pass.
9. Compare and record budgets in bytes, never in rounded kilobytes: a rounded value hides a
   regression smaller than the rounding step.
10. When a test fixture changes, first run the old fixture on the current build, raise only the
    routes that fail, and record the owner's decision for each raised route.
{{end}}

{{define "examples"}}
Clause 1 - a layout load that does not read the route.

```ts
// bad: reading route.id reruns the load on every navigation
export const load: LayoutServerLoad = async ({ route, locals }) => {
  return { chrome: await loadChrome(locals.user, route.id) };
};
```

```ts
// good: the load reruns only when chrome is invalidated
export const load: LayoutServerLoad = async ({ depends, locals }) => {
  depends("app:chrome");
  return { chrome: await loadChrome(locals.user) };
};
```

Clause 2 - an enhanced action refreshes only the data it changed.

```svelte
<form method="POST" use:enhance={() => async ({ update }) => {
  await update();
}}>
  <button>Archive</button>
</form>
```

```svelte
<script lang="ts">
  import { enhance } from "$app/forms";
  import { invalidate } from "$app/navigation";
</script>

<form method="POST" use:enhance={() => async ({ update }) => {
  await update({ invalidateAll: false });
  await invalidate("app:rows");
}}>
  <button>Archive</button>
</form>
```

Clause 3 - apply locally, send once, roll back on refusal.

```ts
// bad: waits for the server before the screen moves
async function move(card: Card, column: string) {
  await send(card.id, column);
  cards = await reload();
}
```

```ts
// good: the screen moves at once and returns when the server refuses
async function move(card: Card, column: string) {
  const before = cards;
  cards = cards.map((item) => (item.id === card.id ? { ...item, column } : item));
  const ok = await send(card.id, column);
  if (!ok) {
    cards = before;
  }
}
```

Clauses 4 and 5 - only the rendered fields, one page at a time.

```ts
// bad: the whole row and the whole table reach the browser
export const load: PageServerLoad = async () => ({ rows: await db.rows.all() });
```

```ts
// good: view-shaped fields, one page, and a cursor
export const load: PageServerLoad = async ({ url }) => {
  const page = await db.rows.page(url.searchParams.get("after"), 50);
  return {
    rows: page.items.map((row) => ({ id: row.id, title: row.title })),
    next: page.next,
  };
};
```

Clause 6 - a closed menu renders nothing, and the trigger is a link.

```svelte
<Menu items={items} />
```

```svelte
<a href={`?menu=${id}`} onclick={(event) => {
  event.preventDefault();
  open = true;
}}>Menu</a>
{#if open}
  <Menu {items} />
{/if}
```

Clause 7 - independent reads in parallel.

```ts
// bad: the second read waits for the first
const user = await loadUser(id);
const orders = await loadOrders(id);
```

```ts
// good: both reads start together
const [user, orders] = await Promise.all([loadUser(id), loadOrders(id)]);
```

Clause 8 - a budget is recorded and only lowered.

```ts
// bad: the budget is raised so the build passes
export const budgets = { "/orders": { htmlBytes: 400_000 } };
```

```ts
// good: lowered after recording the failing before-value of 310_000
export const budgets = { "/orders": { htmlBytes: 240_000 } };
```

Clause 9 - a budget compares bytes.

```ts
// bad: a 600-byte regression rounds away
const sizeKb = Math.round(html.length / 1024);
export const withinBudget = sizeKb <= budgets["/orders"].htmlKb;
```

```ts
// good: the exact byte count is compared and recorded
const sizeBytes = new TextEncoder().encode(html).length;
export const withinBudget = sizeBytes <= budgets["/orders"].htmlBytes;
```
{{end}}

{{define "forbidden"}}
- Reading `url`, `params` or `route` in a load that does not use them.
- `invalidateAll` after an action whose effect is local to one list or card.
- Awaiting the server before a drag or toggle screen reflects the change.
- Returning whole rows, or a whole table, in `data`.
- A closed dialog or menu that renders its content, or a trigger with no link fallback.
- Sequential `await` of independent server reads.
- Raising a size budget to pass a build.
- Comparing or recording a budget in rounded kilobytes.
- Raising every route's budget after a fixture change instead of only the routes the old fixture
  fails on the current build.
{{end}}

{{define "validation"}}
- [ ] Each load reads only the request values it needs; chrome data uses `depends` and `invalidate`.
- [ ] Each enhanced action passes `invalidateAll: false` unless its effect is global.
- [ ] Optimistic screens roll back on refusal.
- [ ] `data` holds view-shaped fields only and every list is paginated.
- [ ] Closed UI renders nothing and keeps a no-JS link.
- [ ] Independent reads use `Promise.all`.
- [ ] A lowered budget records its failing before-value.
{{end}}

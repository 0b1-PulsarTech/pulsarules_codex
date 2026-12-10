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

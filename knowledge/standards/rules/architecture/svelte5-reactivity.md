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
    - forbidden-call
---

# Svelte 5 reactivity

> Each rune has one job. `$derived` computes, `$effect` reaches the outside world, `$state.raw` holds
> data that is replaced whole, and a list is keyed by a stable id. Reactive state that is derived by
> an effect, or a list that is rebuilt on every keystroke, is the usual source of slow screens.

Applies to: `.svelte` and `.svelte.ts` files that use `$state`, `$derived`, `$effect` or `$props`.
Composes with [[atomic-design]]: the route owns the data, the components below it own the reactivity.

{{define "when"}}
- Writing or editing a `<script>` that uses `$state`, `$derived`, `$effect` or `$props`.
- Rendering a list with `{#each}`.
- A component that receives server data and keeps a local editable copy of it.
{{end}}

{{define "must"}}
1. Compute values with `$derived` or `$derived.by`. To reset local editable state when a prop
   changes, use a writable `$derived` and assign to it on input; do not copy the prop in an `$effect`.
2. Keep `$effect` for side effects on the outside world only: DOM (scroll, focus, observers),
   timers, `EventSource`, `Notification`, storage. Every effect that subscribes returns its cleanup.
   `forbidden-call` lists the calls product code may not make and the `allow` globs of the files
   that may; no preset configures it.
3. Hold server-sized arrays and maps (rows, cards, messages) in `$state.raw` and replace them whole;
   use `$state` only for small UI objects that are mutated in place.
4. Key every `{#each}` over data by the item's stable id: `{#each rows as row (row.id)}`. Never key
   by the index or by an object.
5. Split a derivation that costs O(items) from the inputs that change per keystroke: derive the merged
   list in one `$derived`, filter it by the needle in another.
6. Give heavy children stable props: hoist per-item arrays and objects into a `$derived` map outside
   the `{#each}` instead of building literals inline.
7. Render per-item heavy UI (menus, editors, dialogs, a `<select>` with many options) only while it
   is open, or as one shared instance per screen addressed by id; keep the no-JS link per item.
8. Use `untrack` only to seed state from a prop once, or to call a function from an effect without
   subscribing to what it reads.
{{end}}

{{define "examples"}}
Clause 1 - a value that follows a prop is derived, not copied by an effect.

```svelte
<script lang="ts">
  let { event } = $props();
  let date = $state(event.date);
  $effect(() => {
    date = event.date;
  });
</script>

<input type="date" bind:value={date} />
```

```svelte
<script lang="ts">
  let { event } = $props();
  let date = $derived(event.date);
</script>

<input type="date" bind:value={date} />
```

Clause 2 - an effect that subscribes returns its cleanup.

```svelte
<script lang="ts">
  let ticks = $state(0);
  $effect(() => {
    setInterval(() => (ticks += 1), 1000);
  });
</script>

<p>{ticks}</p>
```

```svelte
<script lang="ts">
  let ticks = $state(0);
  $effect(() => {
    const timer = setInterval(() => (ticks += 1), 1000);
    return () => clearInterval(timer);
  });
</script>

<p>{ticks}</p>
```

Clauses 3 and 4 - a server-sized list is replaced whole and keyed by its id.

```svelte
<script lang="ts">
  let { data } = $props();
  let rows = $state(data.rows);
</script>

{#each rows as row}
  <li>{row.title}</li>
{/each}
```

```svelte
<script lang="ts">
  let { data } = $props();
  let rows = $state.raw(data.rows);
</script>

{#each rows as row (row.id)}
  <li>{row.title}</li>
{/each}
```

Clause 5 - the costly merge does not rerun per keystroke.

```ts
// bad: the merge reruns whenever the needle changes
const visible = $derived(
  merge(rows, drafts).filter((row) => row.title.includes(needle)),
);
```

```ts
// good: the merge depends on the data, the filter on the needle
const merged = $derived(merge(rows, drafts));
const visible = $derived(merged.filter((row) => row.title.includes(needle)));
```

Clauses 6 and 7 - stable props, and heavy UI only while open.

```svelte
{#each rows as row (row.id)}
  <RowMenu targets={[row.parent, row.id]} choices={row.options.map(String)} />
{/each}
```

```svelte
<script lang="ts">
  let { rows } = $props();
  let openId = $state<string | null>(null);
  const choices = $derived(
    new Map(rows.map((row) => [row.id, row.options.map(String)])),
  );

  function open(event: MouseEvent & { currentTarget: HTMLAnchorElement }) {
    event.preventDefault();
    openId = event.currentTarget.dataset.id ?? null;
  }
</script>

{#each rows as row (row.id)}
  <a href={`/rows/${row.id}/menu`} data-id={row.id} onclick={open}>Menu</a>
  {#if openId === row.id}
    <RowMenu choices={choices.get(row.id)} />
  {/if}
{/each}
```

Clause 8 - seed once from a prop.

```ts
// bad: the effect resubscribes to the prop it only meant to read once
let draft = $state("");
$effect(() => {
  draft = initial;
});
```

```ts
// good: untrack reads the prop without subscribing
import { untrack } from "svelte";

let draft = $state(untrack(() => initial));
```
{{end}}

{{define "forbidden"}}
- An `$effect` whose body only assigns state from other reactive values; that is a `$derived`.
- An `{#each}` over data with no key, or keyed by the index.
- A subscribing effect with no cleanup.
- A server-sized collection held in a deep `$state` proxy.
- A per-item literal built inline in the `{#each}` markup, or per-item heavy UI rendered while closed.
{{end}}

{{define "validation"}}
- [ ] Every derived value uses `$derived`; no effect only assigns state.
- [ ] Every subscribing `$effect` returns its cleanup.
- [ ] Server-sized collections use `$state.raw` and are replaced whole.
- [ ] Every `{#each}` over data has a key that is a stable id.
- [ ] Expensive derivations are split from per-keystroke inputs; per-item literals are hoisted.
- [ ] Heavy per-item UI renders only while open, with a no-JS link fallback.
{{end}}

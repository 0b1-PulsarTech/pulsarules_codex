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

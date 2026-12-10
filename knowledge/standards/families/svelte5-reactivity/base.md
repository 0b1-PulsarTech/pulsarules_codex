---
family: svelte5-reactivity
languages: [svelte]
---

# Svelte 5 reactivity family

## Applies to

Applies to: `.svelte` and `.svelte.ts` files that use `$state`, `$derived`, `$effect` or `$props`.
Composes with [[atomic-design]]: the route owns the data, the components below it own the reactivity.

## Clauses

### compute-with-derived

Compute values with `$derived` or `$derived.by`. To reset local editable state when a prop
changes, use a writable `$derived` and assign to it on input; do not copy the prop in an `$effect`.

- Forbidden: An `$effect` whose body only assigns state from other reactive values; that is a `$derived`.

- Check: Every derived value uses `$derived`; no effect only assigns state.

### effect-for-outside-world

Keep `$effect` for side effects on the outside world only: DOM (scroll, focus, observers),
timers, `EventSource`, `Notification`, storage. Every effect that subscribes returns its cleanup.

- Forbidden: A subscribing effect with no cleanup.

- Check: Every subscribing `$effect` returns its cleanup.

### server-sized-state-raw

Hold server-sized arrays and maps (rows, cards, messages) in `$state.raw` and replace them whole;
use `$state` only for small UI objects that are mutated in place.

- Forbidden: A server-sized collection held in a deep `$state` proxy.

- Check: Server-sized collections use `$state.raw` and are replaced whole.

### key-each-by-id

Key every `{#each}` over data by the item's stable id: `{#each rows as row (row.id)}`. Never key
by the index or by an object.

- Check: Every `{#each}` over data has a key that is a stable id.

- Forbidden: An `{#each}` over data with no key, or keyed by the index.

### split-expensive-derivations

Split a derivation that costs O(items) from the inputs that change per keystroke: derive the merged
list in one `$derived`, filter it by the needle in another.

- Check: Expensive derivations are split from per-keystroke inputs; per-item literals are hoisted.

### stable-props-for-heavy-children

Give heavy children stable props: hoist per-item arrays and objects into a `$derived` map outside
the `{#each}` instead of building literals inline.

- Forbidden: A per-item literal built inline in the `{#each}` markup, or per-item heavy UI rendered while closed.

### render-heavy-ui-when-open

Render per-item heavy UI (menus, editors, dialogs, a `<select>` with many options) only while it
is open, or as one shared instance per screen addressed by id; keep the no-JS link per item.

- Check: Heavy per-item UI renders only while open, with a no-JS link fallback.

### untrack-only-to-seed

Use `untrack` only to seed state from a prop once, or to call a function from an effect without
subscribing to what it reads.

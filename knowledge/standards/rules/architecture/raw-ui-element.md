---
id: raw-ui-element
name: Raw UI elements
go_counterpart: none
go_counterpart_reason: Raw HTML elements in Svelte markup have no Go equivalent.
description: A project that wraps raw HTML elements in atom components uses the atoms outside the atoms directory, never the raw element.
tags:
    - svelte
    - architecture
analyzers:
    - raw-ui-element
---

# Raw UI elements

> Raw form and table elements are used in exactly one place: the atoms that wrap them. Everything
> else composes the atom, so styling, accessibility and behavior change in one file.

Applies to: `.svelte` files in a project that lists its raw elements under the `elements` param.

{{define "when"}}
- Writing markup in a molecule, organism, template or route.
- Reaching for `<button>`, `<input>`, `<select>` or `<table>` directly.
- A raw element is missing an atom and one has to be added.
{{end}}

{{define "must"}}
1. Use the atom component outside the atoms directory; add the atom first when none exists.
2. Keep the configured `elements` list to the raw elements your atoms wrap.
3. Name the atoms directory in the `atoms_dir` param when it is not `src/lib/presentation/atoms`.
{{end}}

{{define "examples"}}
```svelte
<!-- bad: a molecule reaching for the raw element -->
<form>
  <button type="submit" class="btn">Save</button>
</form>
```

```svelte
<!-- good: the molecule composes the atom -->
<script lang="ts">
  import Button from '$lib/presentation/atoms/Button.svelte';
</script>

<form>
  <Button type="submit">Save</Button>
</form>
```
{{end}}

{{define "forbidden"}}
- A raw listed element outside the atoms directory.
- Listing an element in `elements` that no atom wraps yet.
{{end}}

{{define "validation"}}
- [ ] No `.svelte` file outside the atoms directory opens a listed raw element.
- [ ] Every listed element has an atom under the atoms directory.
{{end}}

---
id: atomic-design
name: Atomic design for Svelte
go_counterpart: none
go_counterpart_reason: Svelte component levels and route load() have no Go package equivalent.
description: Every component under web/src/lib/presentation/ belongs to exactly one level (atoms, molecules, organisms, templates) plus the route as the pages level; the route is the only level that reads data from load() and navigates; templates are layout-only with no state; files stay under the shared ~180-line cap.
tags:
    - svelte
    - architecture
---

# Atomic design for Svelte

> Every component lives in `web/src/lib/presentation/` and belongs to exactly one level: atoms,
> molecules, organisms, or templates. The route (`src/routes/<slice>/`) is the fifth level, pages, and
> the only level that reads `data` from `load()` and decides navigation. Files stay under the shared ~180-line
> cap ([[source-files]]); split along the levels above that bound, not inside one file.

Applies to: `.svelte` components in a project where SvelteKit is the UI/SSR shell over an authorial
domain language (Dart via `+page.server.dart`, or another server-side language). Reach for this
whenever creating, moving, or classifying a component.

{{define "when"}}
- Creating a new `.svelte` component.
- Deciding which directory under `web/src/lib/presentation/` a component belongs in.
- An organism reaches for state, data, or navigation it should not own.
- A file under `presentation/` grows toward or past ~180 lines.
{{end}}

{{define "must"}}
1. Classify a component before writing its first line, into exactly one of five levels:

   | Level | Path | Rule |
   |---|---|---|
   | Atoms | `atoms/` | Single responsibility, no business logic. |
   | Molecules | `molecules/` | A combination of atoms serving one UI function. |
   | Organisms | `organisms/` | A complete screen section; receives callbacks, does not own navigation. |
   | Templates | `templates/` | Layout only: arranges organisms; no state, no data access. |
   | Pages | `src/routes/<slice>/` | The route; reads `data` from `load()`; the only level that navigates. |
2. An organism does not depend on another organism when a molecule already solves the composition -
   reach for the smaller level first.
3. A template is the only level that defines screen structure (the arrangement of organisms), and it
   holds no state of its own - a template that needs a value takes it as a prop from the page that
   uses it.
4. The route is the only level that reads `data` returned by its `load()` and the only level that
   decides where to navigate next; an atom, molecule, organism, or template never calls a
   navigation API and never reads the route's `data` directly - it receives what it needs as props or
   callbacks from the page above it.
5. Keep a component file at or under ~180 lines, the one cap every language shares (`file-size`, no
   separate hard cap for Svelte). When a component grows past that, split it along the
   atomic levels above (extract an organism's sections into molecules, a molecule's pieces into
   atoms) rather than growing one file.
6. One component per file, named for its role, never its screen position (`LeadStatusBadge`, not
   `TopRightBadge`).
7. Before writing markup, search `atoms/` and `molecules/` for a component that already does the job
   and use it.
8. A raw form or table element (`input`, `select`, `textarea`, `button`, `table`) outside `atoms/` is
   a defect: wrap it in an atom and use the atom.
{{end}}

{{define "examples"}}
Clauses 1, 4 and 8 - an organism that owns navigation, reads the route's data and uses a raw button,
against an atom wrapped by an organism that takes callbacks, with the route doing the navigating.

Bad:

```svelte
<script lang="ts">
  import { goto } from "$app/navigation";
  import { page } from "$app/state";
</script>

<button onclick={() => goto("/leads")}>Save {page.data.lead.name}</button>
```

Good:

```svelte
<!-- web/src/lib/presentation/atoms/Button.svelte -->
<script lang="ts">
  let { label, onclick }: { label: string; onclick: () => void } = $props();
</script>

<button type="button" {onclick}>{label}</button>
```

```svelte
<!-- web/src/lib/presentation/organisms/LeadForm.svelte -->
<script lang="ts">
  import Button from "$lib/presentation/atoms/Button.svelte";

  let { saveLabel, onsave }: { saveLabel: string; onsave: () => void } = $props();
</script>

<section>
  <Button label={saveLabel} onclick={onsave} />
</section>
```

```svelte
<!-- src/routes/leads/new/+page.svelte -->
<script lang="ts">
  import { goto } from "$app/navigation";
  import LeadForm from "$lib/presentation/organisms/LeadForm.svelte";

  let { data } = $props();
</script>

<LeadForm saveLabel={data.messages.lead.save} onsave={() => goto("/leads")} />
```
{{end}}

{{define "forbidden"}}
- A component placed outside `web/src/lib/presentation/`, or inside it but not classified into one of
  the five levels.
- An organism importing another organism where a molecule would do.
- A template that holds `$state` or reads data itself instead of receiving it as a prop.
- Any level other than the route reading `load()`'s `data` or calling a navigation API directly.
- A `presentation/` component file that grows past ~180 lines without being split along atomic levels.
- A component file holding more than one component, or a component named by screen position instead
  of role.
- Writing markup without first searching the atoms and molecules for an existing component.
- A raw `input`, `select`, `textarea`, `button` or `table` element outside `atoms/`.
{{end}}

{{define "validation"}}
- [ ] Every component sits under `web/src/lib/presentation/` in exactly one level's directory (or is
  the route itself).
- [ ] No organism depends on another organism where a molecule would resolve it.
- [ ] Templates hold no state and read no data; they only arrange organisms via props.
- [ ] Only the route reads `load()`'s `data` and calls navigation.
- [ ] No `presentation/` file exceeds ~180 lines; a growing file was split along atomic levels.
- [ ] One component per file, named for its role.
- [ ] Atoms and molecules were searched before new markup; no raw form or table element sits outside
  `atoms/`.
{{end}}

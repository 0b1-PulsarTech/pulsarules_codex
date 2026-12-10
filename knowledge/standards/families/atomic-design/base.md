---
family: atomic-design
languages: [svelte]
---

# Atomic design for Svelte family

## Applies to

Applies to: `.svelte` components in a project where SvelteKit is the UI/SSR shell over an authorial
domain language (Dart via `+page.server.dart`, or another server-side language). Reach for this
whenever creating, moving, or classifying a component.

## Clauses

### classify-into-one-level

Classify a component before writing its first line, into exactly one of five levels:

| Level | Path | Rule |
|---|---|---|
| Atoms | `atoms/` | Single responsibility, no business logic. |
| Molecules | `molecules/` | A combination of atoms serving one UI function. |
| Organisms | `organisms/` | A complete screen section; receives callbacks, does not own navigation. |
| Templates | `templates/` | Layout only: arranges organisms; no state, no data access. |
| Pages | `src/routes/<slice>/` | The route; reads `data` from `load()`; the only level that navigates. |

- Forbidden: A component placed outside `web/src/lib/presentation/`, or inside it but not classified into one of
  the five levels.

- Check: Every component sits under `web/src/lib/presentation/` in exactly one level's directory (or is
  the route itself).

### smaller-level-first

An organism does not depend on another organism when a molecule already solves the composition -
reach for the smaller level first.

- Forbidden: An organism importing another organism where a molecule would do.

- Check: No organism depends on another organism where a molecule would resolve it.

### templates-hold-no-state

A template is the only level that defines screen structure (the arrangement of organisms), and it
holds no state of its own - a template that needs a value takes it as a prop from the page that
uses it.

- Forbidden: A template that holds `$state` or reads data itself instead of receiving it as a prop.

- Check: Templates hold no state and read no data; they only arrange organisms via props.

### route-owns-data-and-navigation

The route is the only level that reads `data` returned by its `load()` and the only level that
decides where to navigate next; an atom, molecule, organism, or template never calls a
navigation API and never reads the route's `data` directly - it receives what it needs as props or
callbacks from the page above it.

- Forbidden: Any level other than the route reading `load()`'s `data` or calling a navigation API directly.

- Check: Only the route reads `load()`'s `data` and calls navigation.

### file-size-cap

Keep a component file at or under ~180 lines, the one cap every language shares (`file-size`, no
separate hard cap for Svelte). When a component grows past that, split it along the
atomic levels above (extract an organism's sections into molecules, a molecule's pieces into
atoms) rather than growing one file.

- Forbidden: A `presentation/` component file that grows past ~180 lines without being split along atomic levels.

- Check: No `presentation/` file exceeds ~180 lines; a growing file was split along atomic levels.

### one-component-per-file

One component per file, named for its role, never its screen position (`LeadStatusBadge`, not
`TopRightBadge`).

- Forbidden: A component file holding more than one component, or a component named by screen position instead
  of role.

- Check: One component per file, named for its role.

### search-before-markup

Before writing markup, search `atoms/` and `molecules/` for a component that already does the job
and use it.

- Forbidden: Writing markup without first searching the atoms and molecules for an existing component.

### raw-elements-in-atoms

A raw form or table element (`input`, `select`, `textarea`, `button`, `table`) outside `atoms/` is
a defect: wrap it in an atom and use the atom.

- Forbidden: A raw `input`, `select`, `textarea`, `button` or `table` element outside `atoms/`.

- Check: Atoms and molecules were searched before new markup; no raw form or table element sits outside
  `atoms/`.

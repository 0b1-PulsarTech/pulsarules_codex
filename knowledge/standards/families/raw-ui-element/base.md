---
family: raw-ui-element
languages: [svelte]
---

# Raw UI elements family

## Applies to

Applies to: `.svelte` files in a project that lists its raw elements under the `elements` param.

## Clauses

### use-atoms-outside-atoms-dir

Use the atom component outside the atoms directory; add the atom first when none exists.

- Forbidden: A raw listed element outside the atoms directory.

- Check: No `.svelte` file outside the atoms directory opens a listed raw element.

### keep-configured-elements

Keep the configured `elements` list to the raw elements your atoms wrap.

- Forbidden: Listing an element in `elements` that no atom wraps yet.

- Check: Every listed element has an atom under the atoms directory.

### name-atoms-directory

Name the atoms directory in the `atoms_dir` param when it is not `src/lib/presentation/atoms`.

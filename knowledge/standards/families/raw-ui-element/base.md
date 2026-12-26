---
family: raw-ui-element
languages: [svelte]
---

# Raw UI elements family

## Applies to

Applies to: `.svelte` files in a project that lists its raw elements under the `elements` param, and `.svelte`, `.tsx`, `.jsx` and `.dart` files in a project that lists markup or style shapes under the `shapes` param.

## Clauses

### use-atoms-outside-atoms-dir

Use the atom component outside the atoms directory, and write the markup and style shapes named under `shapes` only in the files that own them; add the atom or design-system component first when none exists.

- Forbidden: A raw listed element outside the atoms directory, or a markup or style match listed under `shapes` outside the files its entry allows.

- Check: No file outside the atoms directory opens a listed raw element, and no file writes markup or style that matches a `shapes` entry outside its `allow` and `files` globs.

### keep-configured-elements

Keep the configured `elements` list to the raw elements your atoms wrap.

- Forbidden: Listing an element in `elements` that no atom wraps yet.

- Check: Every listed element has an atom under the atoms directory.

### name-atoms-directory

Name the atoms directory in the `atoms_dir` param when it is not `src/lib/presentation/atoms`.

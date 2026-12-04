---
id: ts-placement
name: TypeScript placement
---

Governs where code lives in a TypeScript workspace: every member under `packages/<name>/`, listed
in the root `workspaces` field; one public entry per package at `src/index.ts` named in its
`exports` map, everything else under `src/` an implementation detail; an executable in the
package's own `bin/`; server-only SvelteKit code under `src/lib/server/`; a business capability
keeping one name across every package and transport. Reach for it when creating a package,
deciding whether a file is public or internal, or reviewing an `exports` map. It is the TypeScript
analogue of this repo's `code-placement`.

The rules below are the composed ts-placement rule.

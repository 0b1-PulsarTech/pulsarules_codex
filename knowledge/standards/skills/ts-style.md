---
id: ts-style
name: TypeScript style
---

TypeScript style governs the baseline shape of every TypeScript, JavaScript and Svelte script file:
naming with Go's acronym casing, three-group imports, no `any` (`unknown` plus one narrowing at the
boundary), closed unions with exhaustive `switch`, typed boundary values, no flag or output
arguments, whole-value comparison, and no mutable top-level state. Reach for it whenever you write
or edit any `.ts`, `.js` or `.svelte` file, name a module or identifier, write an import block, or
model a closed set of variants. It is the TypeScript analogue of this repo's `go-style`: the floor
beneath every other TypeScript skill, deciding how code is named, imported and shaped, never
architecture or placement.

The rules below are the composed ts-style rule.

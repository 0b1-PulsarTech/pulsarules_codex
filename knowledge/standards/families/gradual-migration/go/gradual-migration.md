---
id: gradual-migration
name: Gradual migration (type alias)
description: Relocate an exported type across a package boundary without a flag-day commit - a type OldName = newpkg.NewName alias at the old path carrying a Deprecated doc-comment marker, callers migrated incrementally, the alias deleted once nothing references it. Optional - reach for it only when the blast radius makes a single-commit move risky.
tags:
    - go
    - architecture
    - refactoring
dependencies:
    - module-boundaries
    - code-placement
target: patterns/architecture/gradual-migration.md
---

# Gradual migration (type alias)

> Move an exported type to its new package home, leave a `type OldName = newpkg.NewName` alias with a
> `// Deprecated: use newpkg.NewName` marker at the old path, migrate callers incrementally, then
> delete the alias. This is the how for a relocation [[module-boundaries]] or [[code-placement]] already
> calls for; it is optional - a small move with few callers is still a single commit.

## Applies to

## When

- [[module-boundaries]] or [[code-placement]] calls for relocating an exported type/function and the
  caller count makes one flag-day commit hard to review.
- Not for a small move with few callers - move it in one commit instead.

## Clauses

### alias-not-fork

### deprecated-marker

### move-then-migrate

### delete-alias

### not-by-default

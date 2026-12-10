---
family: gradual-migration
languages: [go]
---

# Gradual migration family

## Clauses

### alias-not-fork

Leave an alias or a one-line forward at the old path, never a second diverging body.


### deprecated-marker

Mark every alias or forward with `// Deprecated:`, so callers and tooling see the migration signal.


### move-then-migrate

Migrate callers in batches after the move commit, not in it; do a flag-day move instead when the blast radius is small.


### delete-alias

Delete the alias once every caller has migrated.


### not-by-default

Use this pattern only for a risky move, not by default on a small move with few callers.

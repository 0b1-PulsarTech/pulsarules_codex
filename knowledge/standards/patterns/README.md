# `patterns/`

Implementation recipes - the **how**. Each file shows how to apply the rules with working,
self-contained Go code. Code uses generic placeholders (`Foo`, `Bar`, the caller's domain type);
named tools (`remy`, `ent`, `sqlc`, `atlas`, `goverter`, `Fuego`, ...) appear as
canonical reference implementations, not requirements.

Patterns are known-good recipes for recurring problems - mandatory in shape, adaptable in detail.
The `id` in each file's frontmatter is the canonical reference used in `skills.yaml` composition
lists.

## Finding a pattern

Every pattern is a family member: its text lives in
[`../families/<family>/`](../families/README.md), in `<family>/<language>/<id>.md` with its recipe
beside it as `<id>.recipe.md`. There is no pattern file in this tree. The index is generated, so it
cannot go stale: `pulsarules_cli list patterns` prints every pattern with its id, name and composed patterns.

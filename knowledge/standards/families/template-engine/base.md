---
family: template-engine
languages: [go]
---

# Template engine family

## Applies to

Reference tools: `text/template`; a variable-registry engine package.

## Clauses

### variables-as-data

Treat variables as data, not code: build the registry from stored `VariableDef` rows (names are
author-chosen data, never hardcoded enums or message text in Go).

### engine-from-defs

Build the engine from defs + a resolver: `tplate.New().FromDefs(defs, resolver)`.
Make `Resolver` lookups lazy; resolve by an explicit `Resolver.Resolve(source)`, never by reflection.

### missing-key-error

Render via `text/template` with `missingkey=error`: a missing variable surfaces as a render error
(`engine.ApplyTemplateOnMessage`), not a silent blank.

### hidden-variables-separate

Resolve hidden/metadata variables separately via `RetrieveHiddenVariables`; never inline them into
the visible body.
Never evaluate callbacks eagerly.

### positional-targets

For positional external targets, compile named `{{"{{"}}vars}}` to positional `{{"{{"}}1}},{{"{{"}}2}}`
with `CompileToPositional`; reject conditions/logic the target does not support.

### validate-save-render-send

Validate at save, render at send.
Keep the engine a library; per-target formats (system render vs positional/structured external) are per-target adapters.

### engine-per-use

Keep the engine instance per use, not a package-level cache.

---
family: minimalism-go
languages: [go]
---

# Code minimalism - Go tooling family

## Applies to

Applies to: function and method bodies, helper/abstraction/dependency decisions, in a Go project.

## Clauses

### reference-search-before-patch

Before patching a shared symbol, run `go_symbol_references` (the gopls MCP) to enumerate every
caller, then land the fix once at the shared definition instead of at each call site (the Go
instantiation of [[minimalism]]'s root-cause clause).

- Forbidden: Patching a shared symbol's call sites one by one instead of running `go_symbol_references` and
  fixing the shared definition once.

- Check: A shared-symbol bug fix ran `go_symbol_references` and landed once at the root.

### function-size-thresholds

Keep functions inside the thresholds `cyclop`, `funlen`, and `nestif` enforce (cyclomatic
complexity, function length, nesting depth); a function that trips one of them has skipped a rung
of the decision ladder, not found a case the ladder does not cover.

- Check: `cyclop`, `funlen`, and `nestif` are clean (or a `simplification:` marker names the ceiling).

- Forbidden: A function shape only `cyclop`/`funlen`/`nestif` would have caught, shipped with the linter
  silenced instead of simplified.

### delete-dead-code

Delete dead code: `unused` and `unparam` catch an uncalled symbol or parameter in CI, not just in
review. Never `//nolint:unused`/`//nolint:unparam` to keep a symbol nothing calls.

- Forbidden: `//nolint:unused` or `//nolint:unparam` to retain a dead symbol or parameter.

- Check: `unused` and `unparam` are clean; no `//nolint:unused`/`//nolint:unparam` retaining dead code.

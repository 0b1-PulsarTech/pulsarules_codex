---
family: fixture-builder
languages: [go]
---

# Fixture builder family

## Applies to

## Clauses

### shared-helper-package

Keep the builder in a shared `<pkg>test` helper reused across packages, never copy-pasted into each test package.

### valid-baseline-chainable

Seed a valid baseline in `New*` so tests need not set required fields, and let each `With*` override one thing and return the builder.

### immutable-builder

Make the builder immutable, a value receiver whose `With*` returns a copy, so a branched base fixture is unaffected by a later `With*` on a sibling.

### clone-reference-fields

Clone a slice or map field instead of storing the caller's reference.

### conformance-assertion

Pin a produced test double with `var _ Iface = (*impl)(nil)`.

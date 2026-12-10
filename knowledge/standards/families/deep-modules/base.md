---
family: deep-modules
languages: [go]
---

# Deep modules family

## Clauses

### small-interface

Prefer a small interface over a large one: fewer methods, simpler parameters, more hidden inside.
In Go that is a consumer-declared port named for its role (`Repository`, `Sender`, `Resolver`),
never a generic `Port`, and named input structs over long positional parameter lists.

### deletion-test

Apply the deletion test to anything suspected shallow: imagine deleting the module. If complexity
vanishes it was a pass-through - inline it. If complexity reappears across N callers, it earns its
keep - keep and deepen it.

### interface-is-test-surface

Treat the interface as the test surface: callers and tests cross the same seam. Needing to test
past the interface means the module is the wrong shape; never export a collaborator for a test.

### seam-needs-variation

Introduce a seam only when something actually varies across it: one adapter is a hypothetical seam,
two adapters is a real one. Do not add an interface for a single implementation.

### accept-dependencies

Accept dependencies, do not construct them inside; return results rather than hiding side effects,
so the deep module stays verifiable through its surface.

### use-the-glossary

Use the glossary terms (module, interface, seam, depth), not "component", "service", "API", or "boundary".

### measure-depth-by-leverage

Do not measure depth as implementation-lines over interface-lines (it rewards padding the body).

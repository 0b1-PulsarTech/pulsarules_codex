---
family: code-placement
languages: [any]
---

# Code placement family

## Applies to

Applies to: deciding where a file, module, or package belongs, and reviewing a diff for a placement
violation, in any language or repo layout. The horizontal counterpart to [[dependency-rule]]'s
vertical layer direction - this rule is about which top-level boundary a file lives in and which way
a dependency between boundaries may point; [[dependency-rule]] is about the domain's inward-only
layering inside one such boundary. See [[module-boundaries]] for the facade/connascence contract at
a crossed boundary. The concrete directory map is language- and layout-specific: [[code-placement-go]]
(single Go module), [[code-placement-monorepo]], [[code-placement-inner-modules]], and
[[dart-placement]] (Dart pubspec workspace).

## Clauses

### dependency-direction

Dependency direction between a deployable and a library is one-way: a deployable (an app, binary,
or process entry point) may depend on a library; a library never depends on a deployable; no
deployable depends on another deployable - share code by extracting a library instead.

- Forbidden: A library depending on a deployable, or one deployable depending on another instead of sharing a
  library.

- Check: No library depends on a deployable; no deployable depends on another deployable.

### non-api-stays-internal

Code that is not public API stays unreachable from outside the boundary that owns it, enforced by
whatever guarantee the language/toolchain gives (Go's `internal/`, a Dart package's un-exported
`lib/src/`, a module with no barrel export) - never by convention alone where the language offers
a stronger guarantee.

- Forbidden: Non-API code reachable from outside its owning boundary when the language offers a stronger
  guarantee than convention.

- Check: Non-API code is unreachable from outside its boundary via the language's own guarantee.

### name-for-capability

A package or directory is named for the business capability it serves (`billing`, `onboarding`),
never for a technical layer or framework (`usecases/http`, `usecases/db`); the tree reveals the
domain at a glance (see [[module-boundaries]]).

- Forbidden: A framework- or layer-named package/directory (`usecases/http`, `usecases/db`) instead of a
  capability-named one.

- Check: Packages/directories are named for the business capability, not a framework or layer.

### deployable-entry-separate

A deployable's entry point (the composition root that wires dependencies and starts the process)
stays separate from its library code; a library never starts a server, opens a listening socket,
or runs a migration on its own - only the deployable's entry point does.

- Forbidden: A library that starts a server, opens a socket, or runs a migration outside a deployable's entry
  point.

- Check: The deployable's entry point is separate from its library code; only it starts the process.

### keep-directory-small

Keep a source directory small - a Go package, a Dart `lib/src/<capability>/` directory: past 10
non-test source files, split it by responsibility into subdirectories.

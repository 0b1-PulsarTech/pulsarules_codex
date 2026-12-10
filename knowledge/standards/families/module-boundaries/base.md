---
family: module-boundaries
languages: [go]
---

# Module boundaries - cohesion, coupling, connascence family

## Applies to

Applies to: deciding where a boundary goes, designing or reviewing a cross-module facade, naming and
grouping packages, and judging whether to split or merge a module. Vocabulary from Page-Jones's
connascence and Constantine's cohesion/coupling; see [[code-placement]], [[interop]], [[design-patterns]].

## Clauses

### functional-cohesion

Aim for functional cohesion: every file in a package shares one purpose, named for what it does
(a workflow/capability), never a `util`/`common`/`helpers` grab-bag or a `Manager` of unrelated
methods (logical/coincidental cohesion). Do not split a cohesive package - splitting only trades
cohesion for cross-module coupling.

- Check: Packages are functionally cohesive; no `util`/`common`/`helpers` grab-bags.

- Forbidden: `util`/`common`/`helpers` grab-bag packages; a `Manager`-per-entity component set (the entity trap).

### route-through-facade

Route every cross-module call through a consumer-declared facade port; the provider is unaware of
the consumer. No deep import across a module boundary that a port should mediate (see [[interop]]).

- Forbidden: A deep import across a module boundary instead of a consumer-declared facade port.

- Check: Cross-module calls go through a consumer-declared facade port; no deep cross-boundary imports.

### facade-contract-weak-connascence

A cross-facade contract carries only weak, static connascence: Connascence of Name + Type - a small
named interface plus typed DTO structs. Keep Position (use a named parameter struct, not positional
args), Meaning (named constants, not magic values), Algorithm (one owning package both sides call),
and all dynamic connascence (required call order, timing, shared mutable value, shared identity)
behind the facade.

- Forbidden: Leaking Position, Meaning, Algorithm, or any dynamic connascence across a facade (callers depending
  on argument order, magic numbers, a duplicated algorithm, or a required call sequence).

- Check: Facade contracts use named interfaces + typed DTOs (CoN/CoT); no positional/magic-value/algorithm
  or dynamic connascence crosses the boundary.

### refactor-strong-connascence

Refactor strong connascence into weaker forms as it appears (Rule of Degree): magic value -> named
constant; positional args -> a named parameter struct; a duplicated algorithm -> a single shared
function. The farther apart two pieces are, the weaker their coupling must be (Rule of Locality) -
tight coupling is fine within one package, not across a module boundary.

### facade-collapses-fan-out

A facade collapses a consumer's outgoing fan-out to one stable port (low instability `Ce/(Ce+Ca)`):
depend on the port, never on the provider's internals; keep dependency direction one-way (a provider
never imports its consumer).

- Check: One-way dependency direction; no provider-imports-consumer cycle; fan-out collapsed to one port.

- Forbidden: A provider module importing its consumer (two-way coupling / an import cycle across the boundary).

### derive-modules-from-workflows

Derive modules from workflows/actions, not database entities - avoid the entity trap of one
`Manager` per table. Prefer domain/workflow partitioning over technical-layer partitioning so a
change stays inside one module instead of smearing across layers.

- Check: Modules derived from workflows, not entities; a split is justified by a real boundary.

### split-module-out

Split a module out only when a real boundary justifies its own `go.mod` (separate deploy, separate
ownership, or a genuine reuse seam); premature modularization just adds cross-facade chatter.

- Forbidden: Splitting a cohesive package merely to "modularize" - it trades cohesion for coupling.

### stay-on-main-sequence

Keep packages on the main sequence: instability decreases in the dependency direction (Stable
Dependencies - a more-stable, lower-`Ce/(Ce+Ca)` package never imports a less-stable one), and
abstractness tracks stability (Stable Abstractions - the stable, high-fan-in domain package exposes
interfaces/typed contracts, while volatile concretes sit at the leaves). A stable-but-concrete
package (zone of pain) or an abstract package nothing depends on (zone of uselessness) is a smell to
refactor.

- Check: Instability decreases in the dependency direction; the stable domain package is abstract; no
  zone-of-pain (stable+concrete) or zone-of-uselessness (abstract+unused) package.

### no-compat-shims

When the project declares no backward compatibility (before its first release, or by an explicit
policy such as `compat: none`), keep no aliases, redirects, fallbacks or dual reads: delete the old
shape in the same change that introduces the new one, and before the first release edit a migration
in place instead of stacking a corrective one. A published library or any project that has not
declared this keeps its compatibility promise.

- Forbidden: In a project that declared no backward compatibility: an alias, redirect, fallback or dual read kept
  for a compatibility nobody asked for, or a corrective migration stacked before the first release.

- Check: Where the project declared no compatibility, the old shape was deleted in the same change and
  pre-release migrations were edited in place; elsewhere the promise was kept.

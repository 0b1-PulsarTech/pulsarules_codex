---
family: minimalism
languages: [any]
---

# Code minimalism (function scope) family

## Applies to

Applies to: function and method bodies, helper/abstraction/dependency decisions, in any language.
See `minimalism-go` for the Go-concrete tooling (gopls, golangci-lint) that instantiates it.

## Clauses

### understand-before-fixing

Understand the problem before choosing a fix's shape: trace the failing path and name the cause.
The decision ladder below governs how small a fix is, never whether you diagnosed one first.

- Check: The problem was understood (cause traced) before the decision ladder picked a fix's shape.

### walk-decision-ladder

Walk the decision ladder and stop at the first rung that satisfies the task: (1) necessity - does
it need to exist at all? (2) stdlib - does the platform standard library do it? (3) language/
platform feature? (4) reuse what this codebase already has - an existing helper in this package,
or one already reachable through a facade port this package consumes (see [[module-boundaries]],
[[interop]]) - never a new deep import across a module boundary just to reach it, that is a
facade decision, not a minimalism one. (5) an already-imported dependency? (6) one line - make it
one line. (7) only then implement the minimum that works.

- Check: Decision ladder walked; stopped at the first sufficient rung.

- Check: Existing in-package or facade-reachable code was reused before writing new code; no new deep
  import across a module boundary to reach it.

### search-before-writing

Before writing a function, a component, a style box or an exported type, search the repository for
one that already does the job, by name and by body, and call it. When two places need the same body,
move it to one home and make both call it; a copy with a new name is still a copy. Two functions with
the same name and different meanings are not a copy: rename one of them.

- Forbidden: A local function that repeats one a shared module exports.

- Forbidden: Markup or a style box that repeats a component of the design system.

- Forbidden: The same function body in two units.

- Check: The search ran before the new code, and the existing helper, component or type was used.

### fix-the-root-cause

A bug fix targets the root cause, not the symptom: before patching a shared symbol, find every
caller (a references search, cross-reference tool, or IDE find-usages), then land the fix once at
the shared definition instead of at each call site. Where the fix needs a guard, add an early
return of an error, never a `bool`/status parameter the caller branches on (see
[[flag-arguments]], [[command-query-separation]]); a smaller diff is not the correctness argument,
a test that fails against the old code is (see [[verification]]).

- Check: A shared-symbol bug fix found every caller via a references search and landed once at the root;
  any added guard is an early-return error, not a bool/status flag.

### no-speculative-abstraction

Add no abstraction/interface/option/generic/layer that isn't used by >= 2 real call sites today.
No "for the future" indirection. (A consumer-declared interface a rule requires - e.g. a use case
`Repository` - is mandated, not speculative; it stays.)

- Check: No speculative abstraction/interface/option/generic with < 2 real call sites.

- Forbidden: Unrequested abstraction, indirection, or config knobs added "for the future".

### no-redundant-dependency

Add no third-party dependency when the platform standard library or an existing dep covers it; a
new dependency is a design-patterns decision.

- Forbidden: Adding a dependency to save a few lines.

- Check: No new dependency that the standard library or an existing dep already covers.

### prefer-deletion

Prefer deletion over addition, boring over clever, the newest fitting stdlib/platform feature over
hand-rolled. Fewest files/functions that still honour one-concept-per-file. `forbidden-call`
lists the calls a project replaces with a named alternative, with `allow` globs for the files
that may still make them; no preset configures it.

- Check: Newest fitting stdlib/platform feature used instead of hand-rolled.

- Forbidden: Re-implementing what the platform standard library or an already-imported dependency already does.

### mark-deliberate-corners

Document a deliberate corner with a `simplification:` marker comment naming the known ceiling +
upgrade path. Never cut a corner silently.

- Check: Deliberate simplifications carry a `simplification:` ceiling + upgrade comment.

- Forbidden: A silent simplification (an intentional limit with no `simplification:` marker).

### keep-hard-guardrails

NEVER trim the hard guardrails: input validation at trust boundaries, error wrapping/handling (no
data loss), security controls, required observability/audit.

- Forbidden: Cutting validation, error handling, security, or required observability for brevity.

- Check: Validation / error-handling / security / required observability not trimmed.

### scope-guard

Scope guard: this rule stops at the package boundary. It never justifies skipping a facade, the
transactional outbox, a multi-write transaction, DI, or a mandated consumer interface, and never
merging packages. When minimalism and a stop-sign rule disagree, the stop sign wins.

- Forbidden: Using minimalism to justify skipping a facade / outbox / transaction / DI, or merging packages.

- Check: No mandated pattern (facade/outbox/transaction/DI) skipped to "simplify"; no packages collapsed.

### leave-a-check

Non-trivial logic leaves one runnable check behind (smallest failing test); trivial one-liners
 need none.

- Check: Non-trivial logic has one runnable check.

### delete-dead-code

Delete dead code rather than keeping it: no unused functions, variables, or parameters, and no
 commented-out code blocks - version control remembers the old version, so a commented-out block
 is just noise. Never silence a linter/analyzer finding just to keep a symbol nothing calls.
 An exported function or type whose name appears only at its declaration is dead too
 (`unused-export`).
 A value compared with itself and a variable assigned to itself do nothing (`same-sides`).
 A statement after `return`, `throw`, `raise`, `break` or `continue` in the same block never runs (`unreachable-code`).

- Forbidden: Dead code: unused symbols/parameters or commented-out blocks left in the tree; a suppressed
  linter/analyzer finding used to retain an uncalled symbol.

- Check: No dead code: no unused symbols/parameters, no commented-out blocks.

### no-mirrored-branches

An `if` and its `else` that run the same statement with one difference say it twice: choose the
 part that differs, then write the statement once (`mirrored-if`). In Go, the new form is never slower
 and never allocates more than the `else` did: end the `if` with `continue` or `return` when nothing
 runs after it, never take a pointer to choose the target, and keep the `else` when no form ties.

- Check: No `if`/`else` pair repeats one statement with a single difference (`mirrored-if`).

### single-use-declaration

A package-level const or var referenced from only one function is declared inside that function
 (`single-use-declaration`).

- Check: No package-level const or var used by only one function (`single-use-declaration`).

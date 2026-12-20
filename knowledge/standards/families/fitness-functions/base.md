---
family: fitness-functions
languages: [go]
---

# Architecture fitness functions family

## Applies to

Applies to: governing architecture over time. Turns the principles in [[code-placement]],
[[dependency-rule]], [[module-boundaries]], and [[frameworks-as-plugins]] from prose into gates. The
checks live in the build tooling described by [[build]].

## Clauses

### invariant-has-check

Every architectural invariant has a corresponding automated check; if a rule cannot be machine
checked, record why (review-only) instead of leaving it silently ungoverned.

- Forbidden: Stating an architectural rule with no automated check and no recorded review-only justification.

- Forbidden: Boundary rules enforced only by code review or a wiki page.

- Check: Review-only invariants are explicitly recorded as such, not silently ungoverned.

### encode-checks-natively

Encode the checks with Go-native tooling: `depguard` for allowed/denied import sets (layer and
framework boundaries), `go-arch-lint` (or an equivalent `go test` that walks the import graph) for
package-cycle detection and component dependency rules, the `complexity` analyzer for complexity budgets.

- Check: Each architectural invariant maps to a depguard/go-arch-lint/go-test/complexity check.

- Check: Package-cycle detection and import-direction rules are present.

### wire-into-ci

Wire every fitness function into the one Taskfile lint target and run it in CI as a build-failing
gate - not a warning, not a nightly job a human reads (see [[build]]).

- Forbidden: Architecture checks that only warn, or run outside the build-failing CI gate.

- Check: Checks run in the Taskfile lint target and the CI gate as build-failing.

### commit-with-boundary

A fitness function is committed code reviewed like any other: new boundaries land with the check
that enforces them, in the same change.

- Forbidden: A new layer/boundary merged without the fitness function that guards it.

- Check: A new boundary lands with its enforcing fitness function in the same change.

### keep-checks-objective

Keep each check objective and fast (the gate runs on every push); a flaky or subjective "fitness
function" is not one - delete it or make it deterministic.

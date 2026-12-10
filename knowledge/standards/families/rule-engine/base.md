---
family: rule-engine
languages: [go]
---

# Rule engine family

## Applies to

Reference tools: a rule-engine library.

## Clauses

### compose-selectors

Compose selectors with `AndSelector`/`OrSelector` (Composite); model branching with a `RuleTree`
(`on_success`/`on_failure` branches and actions).

### rule-interface

Implement each domain rule type against the library's `Rule` interface:
`Run(ctx context.Context, ev Evaluator) (bool, error)` and `Decode(map[string]any) error`.

### register-constructors

Register each rule type as a typed constructor in the `Registry` at boot; the registry is the
allow-list the whole tree is decoded against.

### validate-at-save

Validate a stored rule tree against the registry at author/save time via `DecodeTree`, rather than
lazily at evaluation time; an unknown type anywhere returns `ErrUnknownRuleType`.

### inject-observer-debouncer

Inject a `RunObserver` to audit why a rule did/didn't fire, and a `Debouncer` to coalesce rapid
inputs before evaluation.

### registry-resolution

Resolve rule types through the `Registry`, never a hard-coded `switch` or reflection in the lib.

### facts-via-evaluator

Read facts in a rule only through the `Evaluator`, never domain state directly.

### actions-through-use-case

Have an action rule call a use case or facade and emit events, never mutating canonical state outside the owning use case.

### injected-registry

Inject the registry, never a package-level or global one, and evaluate decoded rules, never ad-hoc `if` chains.

---
family: strategy-set-registry
languages: [go]
---

# Strategy plus Set registry family

## Applies to

This is the immutable form of the Registry in `[[design-patterns]]`: that Registry accepts
`Register` calls while the program runs, while a Set is composed once at boot and read-only after
it. Prefer the Set whenever the variants are known at startup.

Applies to: more than one interchangeable implementation selected by configuration or stored data.

## Clauses

### no-global-strategies

No package-level `var` map of strategies, and no registration from `init()`.


### switch-only-in-bootstrap

Switch on a driver, provider or mode code only in bootstrap.


### compose-once-fail-on-unknown

Compose the Set once, never mutate it after, and look up by id; an unknown id is an error, never a silent fallback.


### no-reflection-lookup

Find a variant by its id, never by reflection or a global service locator.

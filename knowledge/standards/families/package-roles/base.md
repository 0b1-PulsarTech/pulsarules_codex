---
family: package-roles
languages: [go]
---

# Package roles family

## Applies to

Applies to: naming a new Go package and renaming one that collides with its neighbour.

## Clauses

### role-suffix

Name a package by its role: short, lowercase, one word that ends in exactly one role suffix from
this closed list - `serv` (use case), `repo` (persistence), `rpc` (gRPC server or client), `ctrl`
(HTTP controller), `errs` (error types) - as in `authserv`, `sqliterepo`, `adminrpc`, `authctrl`,
`billingerrs`. Never prefix it with `uc`. A new suffix needs a rule change, not a one-off name.
Test-only packages follow {{clauses "test-package-names"}} instead.

### controller-suffix

A controller or handler package carries the `ctrl` suffix so it never shares a name with the use
case it calls.

### test-package-names

A test-only helper package ends in `test` like the standard library (`apperrtest`); a test double
package starts with `fake` (`fakemeta`); a fixture package ends in `fix` or lives in `fixtures/`.

### generic-name-ban

The generic-name ban of `[[naming]]` applies: never `test`, `testutil`, `helpers`, `util` or
`common` as a package name.

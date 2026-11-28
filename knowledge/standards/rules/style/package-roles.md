---
id: package-roles
name: Role-suffixed package names
description: Name a package by its role with a short role suffix - serv, repo, rpc, ctrl, errs - never a uc prefix, so a controller never shares a name with its use case; test helpers end in test, doubles start with fake, fixtures end in fix.
tags:
    - go
    - style
---

# Role-suffixed package names

> A package name says what the package does for the system. A role suffix keeps neighbours apart: the
> use case `wishlist`, its repository `wishlistrepo`, its controller `wishlistctrl`.

Applies to: naming a new Go package and renaming one that collides with its neighbour.

{{define "when"}}
- Creating a package or choosing its name.
- Two packages in one feature would otherwise share a name.
- Naming a test helper, a test double or a fixture package.
{{end}}

{{define "must"}}
1. Name a package by its role: short, lowercase, one word that ends in exactly one role suffix from
   this closed list - `serv` (use case), `repo` (persistence), `rpc` (gRPC server or client), `ctrl`
   (HTTP controller), `errs` (error types) - as in `authserv`, `sqliterepo`, `adminrpc`, `authctrl`,
   `billingerrs`. Never prefix it with `uc`. A new suffix needs a rule change, not a one-off name.
   Test-only packages follow item 3 instead.
2. A controller or handler package carries the `ctrl` suffix so it never shares a name with the use
   case it calls.
3. A test-only helper package ends in `test` like the standard library (`apperrtest`); a test double
   package starts with `fake` (`fakemeta`); a fixture package ends in `fix` or lives in `fixtures/`.
4. The generic-name ban of `[[naming]]` applies: never `test`, `testutil`, `helpers`, `util` or
   `common` as a package name.
{{end}}

{{define "recipe"}}
```go
// internal/user/userserv/serv.go       package userserv   (use case)
// internal/user/userrepo/repo.go       package userrepo   (persistence)
// internal/user/userctrl/ctrl.go       package userctrl   (HTTP controller)
// internal/user/usererrs/errs.go       package usererrs   (error types)
package userctrl

import (
    "example.test/app/internal/user/usererrs"
    "example.test/app/internal/user/userserv"
)

var _ = userserv.New
var _ = usererrs.ErrNotFound

// Bad: package utils, package ucuser, package user in both the use case and the controller.
```

Every caller reads the role at the call site (`userserv.New`, `usererrs.ErrNotFound`), and a
controller never shares a name with the use case it imports.
{{end}}

{{define "examples"}}
Clauses 1 and 3 - a role suffix; a `fake` prefix.

Bad:

```go
package helpers

func Do() {}
```

Good:

```go
package authserv

type Service struct{}
```

```go
package fakemeta

type Meta struct{}
```
{{end}}

{{define "forbidden"}}
- A `uc` prefix on a use-case package.
- A controller sharing its use case's package name.
- A package named with a generic word (see `[[naming]]`), or a role suffix outside the closed list.
{{end}}

{{define "validation"}}
- [ ] Every package name states its role; no `uc` prefix.
- [ ] A controller package ends in `ctrl`.
- [ ] Test helper, fake and fixture packages follow the `test`/`fake`/`fix` convention.
{{end}}

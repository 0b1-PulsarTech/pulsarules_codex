---
family: dependency-rule-go
languages: [go]
---

# The Dependency Rule - Go package denylist family

## Applies to

Applies to: a Go project laid out per [[code-placement]]. Composes with [[dependency-rule]].

## Clauses

### domain-imports-no-infra

`internal/domain/{entities,usecases}` imports no `database/sql`, SQL driver, ORM/ent runtime,
`net/http`, `google.golang.org/grpc`, proto package, web framework, or other infra/transport
package - only the standard library, the domain itself, and its own ports.

- Forbidden: A domain (`entities`/`usecases`) package importing infra, transport, a DB driver, an ORM runtime,
  a proto package, or a web framework.

- Check: No infra/transport/driver/ORM/proto/framework import inside `internal/domain/`.

### depguard-encodes-domain

`depguard` encodes the domain import denylist in the linter config, so a violation fails CI, not
just review.

- Forbidden: A domain import denylist that exists only in prose, with no `depguard` entry.

- Check: `depguard` encodes the domain import denylist.

### pick-concrete-detail

Pick the concrete detail (driver, framework, transport) only at the composition root
(`cmd/<app>`); the domain stays unaware of which one was chosen.

- Check: The concrete detail is chosen at `cmd/<app>`, not in the domain.

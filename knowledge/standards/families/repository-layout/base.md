---
family: repository-layout
languages: [go]
---

# Repository layout family

## Applies to

Reference tools: `sqlc`, `goverter`, a DB error wrapper.

## Clauses

### unexported-queries-and-converter

Hold an unexported `*dbgen.Queries` plus a converter in the repo, and assert the consumer interface.

### convert-rows-to-domain

Convert rows to domain DTOs before every exported method returns, never returning `dbgen.*` row types.

### dbgen-confined

Import `dbgen` only inside `internal/infra/repositories/`.

### wrap-sql-errors

Wrap SQL errors via the DB error mapper.

### di-registers-both-bindings

Register the concrete and interface bindings in `di.go`, with no `switch dialect` in this package (bootstrap owns it).

### no-string-built-sql

Never build SQL by string.

### generated-code-not-hand-edited

Write the converter interface by hand and generate its impl; never edit generated query or mapper code by hand.

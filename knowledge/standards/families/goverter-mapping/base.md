---
family: goverter-mapping
languages: [go]
---

# goverter mapping family

## Applies to

Reference tools: `github.com/jmattheis/goverter`.

## Clauses

### generate-the-mapping

Hand-write the converter interface with `//goverter:*` directives and let goverter generate the mapping, never hand-rolling it (forgotten-field risk).

### generated-file-untouched

Regenerate `converter_gen.go` via the mappers task, never editing it by hand.

### rows-stay-in-repository

Convert rows to domain DTOs before every exported repository method returns, never returning `dbgen.*` row types.

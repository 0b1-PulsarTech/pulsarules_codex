---
id: goverter-mapping
name: goverter mapping
description: Convert generated rows to domain DTOs with a compile-time-checked goverter converter; no generated row type escapes a repository.
tags:
    - go
    - database
dependencies:
    - database
target: patterns/infra/goverter-mapping.md
---

# goverter mapping

> Convert generated rows to domain DTOs with a compile-time-checked goverter converter. Hand-write
> the converter interface; the implementation is generated. No generated row type escapes a
> repository.

## Applies to

## When

- Mapping generated rows to domain entities (and back).
- Avoiding forgotten-field bugs at the persistence boundary.

## Clauses

### generate-the-mapping

### generated-file-untouched

### rows-stay-in-repository

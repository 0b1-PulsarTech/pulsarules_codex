---
family: coded-errors
languages: [go]
---

# Coded domain error family

## Applies to

Applies to: a domain whose errors cross a transport or persistence boundary.

## Clauses

### one-base-type

Give each domain one base error type with `Is`, `Unwrap` and a code, and one constructor per category, never a second base type.

### one-transport-table

Map every code to every transport through a single table with an entry per code, never letting a transport choose its own status mapping.

### one-converter-per-driver

Convert each driver error in one per-driver function, matching driver error strings only there, so no driver error leaks past it.

### sentinels

Make sentinels `*Error` values with a code, living with the codes in the package's `errors.go`.

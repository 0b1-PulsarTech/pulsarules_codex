---
id: bit-flag-enum
name: Bit-flag enum
description: A set of flags or capabilities is a bit enum - a small unsigned type with one iota bit per flag and a Has method - used instead of a list of booleans or closure options.
tags:
    - go
    - types
dependencies:
    - types
target: patterns/domain/bit-flag-enum.md
---

# Bit-flag enum

> Flags that combine freely are bits in one small unsigned integer: compact, comparable, storable in
> one column and testable with one method. Reach for it before a struct of booleans or a stack of
> functional options that only toggle.

## Words

- bit: 1 << iota
- has: Has

## Applies to

## When

- Three or more booleans travel together, or options only switch features on.
- A capability set is stored or sent as one number.

## Clauses

### bit-per-flag

### membership-method

### one-concept-wide-type

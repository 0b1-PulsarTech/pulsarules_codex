---
id: bit-flag-enum
name: Bit-flag enum
description: A set of flags or capabilities is a bit enum - a small unsigned type with one iota bit per flag and a Has method - used instead of a list of booleans or closure options.
tags:
    - go
    - types
dependencies:
    - types
---

# Bit-flag enum

> Flags that combine freely are bits in one small unsigned integer: compact, comparable, storable in
> one column and testable with one method. Reach for it before a struct of booleans or a stack of
> functional options that only toggle.

Applies to: a closed set of independent on/off capabilities or options.

{{define "when"}}
- Three or more booleans travel together, or options only switch features on.
- A capability set is stored or sent as one number.
{{end}}

{{define "recipe"}}
```go
type Capability uint8

const (
    CapRead Capability = 1 << iota
    CapWrite
    CapDelete
)

func (set Capability) Has(flag Capability) bool { return set&flag == flag }
```

Bad, a struct of booleans that grows a field and a call-site edit per capability:

```go
type Caps struct{ Read, Write, Delete bool }
```

Good, one value that combines and tests with one method:

```go
caps := CapRead | CapWrite
if !caps.Has(CapDelete) {
    return ErrForbidden
}
```

`Has(0)` is true for every set, because the empty flag is a subset of anything; never define a zero
flag, and do not pass a computed value that may be zero. Combine flags with `|` at the call site, so
the type needs no `With` method.

Pick a type wide enough for the set (`uint8` holds 8 flags, `uint16` 16, `uint32` 32, `uint64` 64).
A typed constant that overflows its type fails to compile, so the ninth flag of a `uint8` forces you
to widen the type, and widening changes the stored or serialized form: decide the width up front.
{{end}}

{{define "forbidden"}}
- A struct of booleans or a closure per flag when the options only toggle.
- Mixing flags of different concepts in one type.
- Reading a flag by comparing to a literal number instead of `Has`.
{{end}}

{{define "validation"}}
- [ ] Each flag is one `1 << iota` bit of a named unsigned type.
- [ ] A `Has` method tests membership.
- [ ] The type is wide enough for the set, holds one concept, and defines no zero flag.
{{end}}

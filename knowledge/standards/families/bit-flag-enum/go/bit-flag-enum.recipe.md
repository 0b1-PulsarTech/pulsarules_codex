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

`{{.has}}(0)` is true for every set, because the empty flag is a subset of anything; never define a zero
flag, and do not pass a computed value that may be zero. Combine flags with `|` at the call site, so
the type needs no `With` method.

Pick a type wide enough for the set (`uint8` holds 8 flags, `uint16` 16, `uint32` 32, `uint64` 64).
A typed constant that overflows its type fails to compile, so the ninth flag of a `uint8` forces you
to widen the type, and widening changes the stored or serialized form: decide the width up front.

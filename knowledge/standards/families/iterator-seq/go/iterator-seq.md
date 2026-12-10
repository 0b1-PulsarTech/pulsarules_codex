---
id: iterator-seq
name: Iterator with iter.Seq
description: Expose a traversal as a Go 1.23+ iter.Seq / iter.Seq2 push iterator - validate eagerly and return the error, then a func(yield) that stops when yield returns false; range-over-func lets callers break, filter, and compose without materializing a slice.
tags:
    - go
    - architecture
dependencies:
    - effective-go
target: patterns/architecture/iterator-seq.md
---

# Iterator with iter.Seq

> When a producer yields a sequence a caller consumes lazily, return an `iter.Seq[T]`
> (`func(yield func(T) bool)`) instead of a materialized `[]T` or a hand-rolled cursor. Validate the
> inputs eagerly and return `(iter.Seq[T], error)` so setup errors surface before iteration; the
> sequence body then yields items and must stop when `yield` returns false so `break`/early-return in
> the caller's `range` actually halts work. Use `iter.Seq2[K,V]` for pairs.

## Applies to

## When

- A producer yields many items a caller consumes one at a time (decode, scan, paginate, walk a tree).
- The caller wants to break early, filter, or compose the traversal without a full slice in memory.
- A traversal currently returns a big `[]T`, exposes an ad-hoc cursor, or takes a visitor callback.

## Clauses

### honor-yield

### validate-eagerly

### no-materialized-slice

### release-resources

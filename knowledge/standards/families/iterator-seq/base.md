---
family: iterator-seq
languages: [go]
---

# Iterator with iter.Seq family

## Clauses

### honor-yield

Stop the sequence body when `yield` returns false, so the caller can break and work halts.


### validate-eagerly

Validate at the call, so a setup error does not surface mid-range.


### no-materialized-slice

Return an `iter.Seq[T]` rather than a large `[]T` when the caller consumes lazily.


### release-resources

Open and defer-close a resource inside the sequence function, so an early break leaks nothing.

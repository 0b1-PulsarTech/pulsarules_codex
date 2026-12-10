```go
func Decode(encoded []byte) (iter.Seq[Entry], error) {
    if len(encoded) == 0 {
        return nil, fmt.Errorf("%w: empty", ErrMalformed)
    }
    body := encoded[1:]

    return func(yield func(Entry) bool) {
        for off := 0; off < len(body); off += entrySize {
            if !yield(entryAt(body, off)) {
                return // caller broke - stop, run no more work
            }
        }
    }, nil
}
```

Consume it with range-over-func; `break` propagates through `yield` returning false:

```go
for entry := range seq {
    if entry.ID == want {
        found = entry
        break
    }
}
```

For key/value traversal use `iter.Seq2[K, V]` (`func(yield func(K, V) bool)`). If the sequence owns a
resource (a file, a DB rows handle), open it inside the function and `defer close` there so it is
released when iteration ends or the caller breaks.

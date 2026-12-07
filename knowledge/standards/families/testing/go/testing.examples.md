{{clauses "table-driven" "every-failure" "whole-compare"}} - a table-driven unit test (slice `testCases`, row `testCase`, `t.Parallel()` outer and inner, success and every failure branch).

```go
func TestParseStatus(t *testing.T) {
    t.Parallel()

    testCases := []struct {
        name    string
        input   string
        want    Status
        wantErr error
    }{
        {"draft", "draft", StatusDraft, nil},
        {"unknown", "xyz", "", ErrUnknownStatus},
    }
    for _, testCase := range testCases {
        t.Run(testCase.name, func(t *testing.T) {
            t.Parallel()
            got, err := ParseStatus(testCase.input)
            if !errors.Is(err, testCase.wantErr) {
                t.Fatalf("err = %v, want %v", err, testCase.wantErr)
            }
            if got != testCase.want {
                t.Fatalf("got = %v, want %v", got, testCase.want)
            }
        })
    }
}
```

{{clauses "fake-time"}} - deterministic time with `testing/synctest` (a fake clock advances only when every goroutine is blocked; no real sleep, no clock or `now func()` argument).

```go
synctest.Test(t, func(t *testing.T) {
    start := time.Now()
    debouncer := NewDebouncer(quiet)
    debouncer.Push("a")
    debouncer.Push("b")
    <-debouncer.Fired() // blocking here lets the fake clock jump to the quiet deadline
    if got := time.Since(start); got != quiet {
        t.Fatalf("fired after %v, want %v", got, quiet)
    }
})
```

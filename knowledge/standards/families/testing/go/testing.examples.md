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

{{clauses "fixture-builders"}} - absence is a named method, and the chain ends in `Build()`.

Bad:

```go
token := Token{ID: 7, Scope: "read", ExpiresAt: time.Time{}}
```

Good:

```go
type TokenBuilder struct{ token Token }

func NewTokenBuilder() TokenBuilder {
	return TokenBuilder{token: Token{ID: 1, Scope: "read", ExpiresAt: farFuture()}}
}

func (builder TokenBuilder) WithoutExpiration() TokenBuilder {
	builder.token.ExpiresAt = time.Time{}
	return builder
}

func (builder TokenBuilder) Build() Token { return builder.token }

func farFuture() time.Time { return time.Date(2999, time.January, 1, 0, 0, 0, 0, time.UTC) }
```

{{clauses "e2e-post-state"}} - one typed matcher zeroes the volatile fields, then compares the whole value.

Bad:

```go
func assertTicket(tb testing.TB, got Ticket) {
	tb.Helper()
	if got.Status != "closed" || got.Owner != "acme" {
		tb.Fatalf("ticket = %+v", got)
	}
	if diff := cmp.Diff(want, got, cmpopts.IgnoreFields(Ticket{}, "ID")); diff != "" {
		tb.Fatal(diff)
	}
}
```

Good:

```go
func MatchTicket(tb testing.TB, got, want Ticket) {
	tb.Helper()
	got.ID, got.UpdatedAt = 0, time.Time{}
	want.ID, want.UpdatedAt = 0, time.Time{}
	if got != want {
		tb.Fatalf("ticket = %+v, want %+v", got, want)
	}
}
```

{{clauses "e2e-case"}} - a case is a value of seed, runner and matchers.

Bad:

```go
func TestCloseTicket(t *testing.T) {
	engine := NewEngine(t)
	engine.DB.Insert(Ticket{ID: 1, Status: "open"})
	engine.Client.Post("/tickets/1/close")
	MatchTicket(t, engine.DB.Ticket(1), Ticket{Status: "closed"})
}
```

Good:

```go
type Step func(tb testing.TB, engine *Engine)

type Case struct {
	Name     string
	Seed     Step
	Run      Step
	Matchers []Step
}

func TestCloseTicket(t *testing.T) {
	t.Parallel()
	testCases := []Case{
		{Name: "open ticket", Seed: SeedOpenTicket, Run: PostClose, Matchers: []Step{TicketClosed}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.Name, func(t *testing.T) {
			t.Parallel()
			engine := NewEngine(t)
			testCase.Seed(t, engine)
			testCase.Run(t, engine)
			for _, match := range testCase.Matchers {
				match(t, engine)
			}
		})
	}
}
```

{{clauses "red-before-code"}} - the red run comes before the code.

```text
bad:  write the handler -> write its test -> green on the first run
      then undo the handler, watch the test fail and report that as the red output
good: write the test -> run it, keep "status = 201, want 400" -> write the check -> run it, green
      -> one commit holds the test and the check
```

A new function gets its red from an empty one that stays out of history.

```go
// bad: the commit keeps the empty function beside its test, and the body arrives in a later commit
package task

func Slug(title string) string { return "" }
```

```go
// good: the empty function was local only, and the red it gave is kept
//   func Slug(title string) string { return "" }
//   $ go test -run TestSlug ./task
//   Slug("Ship It") = "", want "ship-it"
// the body replaced it, and one commit holds slug.go and slug_test.go
package task

import "strings"

func Slug(title string) string {
	return strings.ReplaceAll(strings.ToLower(title), " ", "-")
}
```

{{clauses "unit-first-coverage" "one-layer-per-unit-test"}} - the HTTP test stops at the rule, and the rule test stops at the
repository.

```go
// bad: the HTTP test builds the real rule and a database to learn that an empty title answers 400
func TestHandler_CreateTask_EmptyTitle(t *testing.T) {
	handler := NewHandler(task.New(taskrepo.New(factory.NewDB(t))))
	req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{}`))
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
}
```

```go
// good: the rule is a port of the handler, so the test asks only what HTTP does with its answer
type creatorMock struct{ err error }

func (mock creatorMock) Create(context.Context, string) error { return mock.err }

func TestHandler_CreateTask(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		ruleErr error
		want    int
	}{
		{name: "a created task answers 201", want: http.StatusCreated},
		{name: "the rule's empty title answers 400", ruleErr: task.ErrEmptyTitle, want: http.StatusBadRequest},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(`{"title":"ship"}`))
			rec := httptest.NewRecorder()
			NewHandler(creatorMock{err: testCase.ruleErr}).ServeHTTP(rec, req)
			if rec.Code != testCase.want {
				t.Errorf("status = %d, want %d", rec.Code, testCase.want)
			}
		})
	}
}
```

```go
// good: the repository is a port of the rule, so the rule test needs no database
type repositoryMock struct{ saved []string }

func (mock *repositoryMock) Save(_ context.Context, title string) error {
	mock.saved = append(mock.saved, title)
	return nil
}

func TestUseCase_Create(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		title   string
		want    []string
		wantErr error
	}{
		{name: "a title is saved", title: "ship", want: []string{"ship"}},
		{name: "an empty title never reaches the repository", wantErr: ErrEmptyTitle},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			repo := &repositoryMock{}
			err := New(repo).Create(t.Context(), testCase.title)
			if !errors.Is(err, testCase.wantErr) {
				t.Fatalf("err = %v, want %v", err, testCase.wantErr)
			}
			if !slices.Equal(repo.saved, testCase.want) {
				t.Errorf("saved = %v, want %v", repo.saved, testCase.want)
			}
		})
	}
}
```

{{clauses "integrated-proves-wiring"}} - only the assembled server sees a missing binding or route.

```text
bad:  handler and rule tests green, no integrated case -> the route was never mounted, it answers 404
good: one integrated case boots the server through the engine factory of `integration-tests` and
      posts a task -> a missing binding, route or migration fails it
```

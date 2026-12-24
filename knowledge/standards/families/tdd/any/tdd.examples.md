{{clauses "red-before-code"}} - the red run comes before the code.

```text
bad:  write the handler -> write its test -> green on the first run
      then undo the handler, watch the test fail and report that as the red output
good: write the test -> run it, keep "status = 201, want 400" -> write the check -> run it, green
      -> one commit holds the test and the check
```

{{clauses "unit-first-coverage"}} - the status is a unit test, not an integrated one.

```go
// bad: a booted server and a database to learn that an empty title answers 400
func TestCreateTaskRoute_EmptyTitle(t *testing.T) {
	srv := NewEngine(t)

	res, err := srv.Client().Post(srv.URL+"/tasks", "application/json", strings.NewReader(`{}`))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	if res.StatusCode != http.StatusBadRequest {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusBadRequest)
	}
}
```

```go
// good: the handler runs in process with a fake; the title rule has its own unit test
func TestHandler_CreateTask(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
		want int
	}{
		{name: "an empty title is rejected", body: `{}`, want: http.StatusBadRequest},
		{name: "a title creates the task", body: `{"title":"ship"}`, want: http.StatusCreated},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequest(http.MethodPost, "/tasks", strings.NewReader(testCase.body))
			rec := httptest.NewRecorder()
			NewHandler(fakeCreator{}).ServeHTTP(rec, req)
			if rec.Code != testCase.want {
				t.Errorf("status = %d, want %d", rec.Code, testCase.want)
			}
		})
	}
}
```

package deferredcommit

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func analyzeAt(t *testing.T, name, source string) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(name, []byte(source)); err != nil {
		t.Fatal(err)
	}
	read := func(string) ([]byte, bool) { return nil, true }
	units := syntax.NewCache(
		[]syntax.Provider{gosyntax.New(cache)},
		syntax.Corpus{
			Sources: []syntax.Source{{Path: name}}, Read: read,
			Module: func() string { return "" },
		},
	)
	return NewAnalyzer().Analyze(&pass.Context{
		Syntax: units,
		ChangedFiles: []pass.FileChange{{
			Path: name, Extension: ".go", IsTest: strings.HasSuffix(name, "_test.go"),
		}},
	})
}

func sourceOf(signature, body string) string {
	return "package acme\n\nfunc run" + signature + " {\n" +
		"\tvar onFinish tx.OnFinishFunc\n\tonFinish, err = repo.BeginTx(ctx, nil)\n" +
		body + "\n}\n"
}

const named = "() (err error)"

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		signature string
		body      string
	}{
		{
			"finisher takes the nil check",
			named,
			`defer func() { err = errors.Join(err, onFinish(err == nil)) }()`,
		},
		{"reversed nil check", named, `defer func() { _ = onFinish(nil == err) }()`},
		{"finisher takes the error", named, `defer func() { err = onFinish(err) }()`},
		{
			"finisher commits under the nil branch",
			named,
			`defer func() { if err == nil { err = onFinish(true) } }()`,
		},
		{
			"commit under the nil branch",
			named,
			`defer func() { if err == nil { err = db.Commit() } else { _ = db.Rollback() } }()`,
		},
		{
			"commit in a nested if header",
			named,
			`defer func() { if err == nil { if cause := db.Commit(); cause != nil { err = cause } } }()`,
		},
		{
			"commit after the error returns early",
			named,
			`defer func() {
				if err != nil {
					_ = db.Rollback()
					return
				}
				err = db.Commit()
			}()`,
		},
		{
			"commit in the else of the error branch",
			named,
			`defer func() { if err != nil { _ = db.Rollback() } else { err = db.Commit(ctx) } }()`,
		},
		{
			"finish on the begun transaction",
			named,
			`sqlTx, err := db.BeginTx(ctx, nil)
			defer func() { err = sqlTx.Finish(err) }()`,
		},
		{
			"function literal with its own result",
			"()",
			`run := func() (err error) {
				finish, err := repo.BeginTx(ctx, nil)
				defer func() { err = finish(err == nil) }()
				return nil
			}
			_ = run`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeAt(t, "acme.go", sourceOf(testCase.signature, testCase.body))
			if len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %v", len(got), got)
			}
		})
	}
}

func TestAnalyzer_AnalyzeSilent(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		signature string
		body      string
	}{
		{
			"deferred rollback with a last commit",
			named,
			`defer func() { err = errors.Join(err, onFinish(false)) }()
			return onFinish(true)`,
		},
		{
			"rollback on error only",
			named,
			`defer func() { if err != nil { _ = db.Rollback() } }()
			return db.Commit()`,
		},
		{"unconditional commit", named, `defer func() { _ = db.Commit() }()`},
		{
			"a done flag joins the condition",
			named,
			`defer func() { if done && err == nil { err = db.Commit() } }()`,
		},
		{
			"a done flag joins the argument",
			named,
			`defer func() { _ = onFinish(done && err == nil) }()`,
		},
		{
			"a done flag returns first",
			named,
			`defer func() {
				if !done {
					_ = db.Rollback()
					return
				}
				if err == nil {
					err = db.Commit()
				}
			}()`,
		},
		{
			"a done flag sets the error first",
			named,
			`defer func() {
				if !done {
					err = errAborted
				}
				err = onFinish(err == nil)
			}()`,
		},
		{
			"another condition guards the commit",
			named,
			`defer func() { if done { err = onFinish(err == nil) } }()`,
		},
		{
			"recover in the same defer",
			named,
			`defer func() {
				if cause := recover(); cause != nil {
					_ = onFinish(false)
					panic(cause)
				}
				err = onFinish(err == nil)
			}()`,
		},
		{
			"recover in another defer",
			named,
			`defer func() { err = onFinish(err == nil) }()
			defer func() { if cause := recover(); cause != nil { err = asError(cause) } }()`,
		},
		{
			"a helper takes the error address",
			named,
			`defer func() { err = onFinish(err == nil) }()
			defer capture(&err)`,
		},
		{
			"the error is a local, not a result",
			"() error",
			`defer func() { _ = onFinish(err == nil) }()`,
		},
		{
			"the defer declares its own error",
			named,
			`defer func() { err := flush(); if err == nil { _ = db.Commit() } }()`,
		},
		{
			"an if header declares its own error",
			named,
			`defer func() { if err := flush(); err == nil { _ = db.Commit() } }()`,
		},
		{"the nil check reaches a logger", named, `defer func() { report(err == nil) }()`},
		{
			"finish on a trace span",
			named,
			`span := tracer.Begin(ctx)
			defer func() { span.Finish(err) }()`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := analyzeAt(t, "acme.go", sourceOf(testCase.signature, testCase.body))
			if len(got) != 0 {
				t.Fatalf("got %d findings, want 0: %v", len(got), got)
			}
		})
	}
}

func TestAnalyzer_AnalyzeOtherBegins(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		body string
	}{
		{
			"a begin that opens no transaction",
			"ctx, end, err := tracer.BeginSpan(ctx)\ndefer func() { end(err) }()",
		},
		{
			"another value built from the transaction",
			"sqlTx, err := db.BeginTx(ctx, nil)\nend := metrics.Track(ctx, sqlTx)\n" +
				"defer func() { end(err) }()",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := analyzeAt(t, "acme.go", sourceOf(named, testCase.body)); len(got) != 0 {
				t.Fatalf("got %d findings, want 0: %v", len(got), got)
			}
		})
	}
}

func TestAnalyzer_AnalyzeBeginShapes(t *testing.T) {
	t.Parallel()

	const deferred = "defer func() { err = finish(err) }()"
	testCases := []struct {
		name    string
		begin   string
		settled string
	}{
		{"context first", `ctx, finish, err = dbrock.BeginTx(ctx, uc.repo)`, deferred},
		{
			"context and scope first",
			`ctx, scope, finish, err = dbrock.BeginScope(ctx, uc.repo)`,
			deferred,
		},
		{"discarded scope", `ctx, _, finish, err = dbrock.BeginScope(ctx, uc.repo)`, deferred},
		{"scope first", `scope, finish, err := uc.repo.BeginScope(ctx)`, deferred},
		{"scope with options", `_, finish, err := repo.BeginScopeWith(ctx, options)`, deferred},
		{"snapshot scope", `scope, finish, err = uc.runs.BeginSnapshotScope(ctx)`, deferred},
		{"savepoint", `finish, err := repo.BeginSavepoint(ctx)`, deferred},
		{"private write helper", `finish, err = repo.beginWrite(ctx)`, deferred},
		{"plain begin", `finish, err := repo.Begin(ctx)`, deferred},
		{
			"finisher built from the begun transaction",
			"sqlTx, err := dbscope.Begin(ctx, db)\nfinish := dbtx.Finish(ctx, sqlTx)",
			deferred,
		},
		{
			"scope built over the begun transaction",
			"sqlTx, err := dbscope.Begin(ctx, db)\nscope := dbscope.NewScope(ctx, sqlTx)",
			`defer func() { err = scope.Finish(err) }()`,
		},
		{
			"finisher typed by its declaration",
			"var finish dbrock.OnFinishFunc\nctx, finish, locked, err = thread.Open(ctx, repo, id)",
			deferred,
		},
		{
			"finish on the opened scope",
			`scope, _, err := repo.BeginScope(ctx)`,
			`defer func() { err = scope.Finish(err) }()`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			source := sourceOf(named, testCase.begin+"\n"+testCase.settled)
			if got := analyzeAt(t, "acme.go", source); len(got) != 1 {
				t.Fatalf("got %d findings, want 1: %v", len(got), got)
			}
		})
	}
}

func TestAnalyzer_AnalyzeAdvice(t *testing.T) {
	t.Parallel()

	const (
		commitLast = "defer the rollback and commit explicitly as the last step of the success path"
		settle     = "settle it in a function deferred directly, as in defer scope.Settle(&err), " +
			"that recovers, rolls back and panics again"
	)
	testCases := []struct {
		name string
		body string
		line int
		want string
	}{
		{"a commit flag", `defer func() { err = onFinish(err == nil) }()`, 6, commitLast},
		{"a commit call", `defer func() { if err == nil { err = db.Commit() } }()`, 6, commitLast},
		{"a finisher that takes the error", `defer func() { err = onFinish(err) }()`, 6, settle},
		{
			"a finish method that takes the error",
			"scope, _, err := repo.BeginScope(ctx)\ndefer func() { err = scope.Finish(err) }()",
			7, settle,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			want := finding.Finding{
				AnalyzerID: ID, Severity: finding.SeverityWarning, Category: finding.CatAST,
				File: "acme.go", Line: testCase.line, Suggestion: testCase.want,
				Message: "a deferred commit keyed on the error also runs on a panic, " +
					"while the error is still nil",
			}
			got := analyzeAt(t, "acme.go", sourceOf(named, testCase.body))
			if len(got) != 1 || got[0] != want {
				t.Fatalf("got %+v, want %+v", got, want)
			}
		})
	}
}

func TestAnalyzer_AnalyzeTestFile(t *testing.T) {
	t.Parallel()

	source := sourceOf("() (err error)", `defer func() { err = onFinish(err == nil) }()`)
	if got := analyzeAt(t, "acme_test.go", source); len(got) != 0 {
		t.Fatalf("got %v, want no finding in a test file", got)
	}
}

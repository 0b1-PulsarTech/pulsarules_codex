package migrationdml

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		rel     string
		body    string
		params  pass.ParamSet
		want    int
		message string
	}{
		{
			name:    "update flagged",
			rel:     "db/migrations/001.sql",
			body:    "UPDATE t SET a = 1;",
			want:    1,
			message: "UPDATE",
		},
		{
			name:    "root migrations dir",
			rel:     "migrations/001.sql",
			body:    "DELETE FROM t;",
			want:    1,
			message: "DELETE",
		},
		{name: "ddl only", rel: "db/migrations/001.sql", body: "CREATE TABLE t (a int);"},
		{name: "outside migrations", rel: "db/queries/q.sql", body: "UPDATE t SET a = 1;"},
		{name: "not sql", rel: "db/migrations/001.txt", body: "UPDATE t SET a = 1;"},
		{
			name: "marked seed allowed", rel: "db/migrations/002.sql",
			body: "-- pulsarules:reference-seed country codes\nINSERT INTO t VALUES (1);",
		},
		{
			name:    "marker without reason flagged twice",
			rel:     "db/migrations/003.sql",
			body:    "-- pulsarules:reference-seed\nINSERT INTO t VALUES (1);",
			want:    2,
			message: "needs a reason",
		},
		{
			name:    "orphan marker without reason",
			rel:     "db/migrations/004.sql",
			body:    "SELECT 1;\n-- pulsarules:reference-seed\nSELECT 2;",
			want:    1,
			message: "needs a reason",
		},
		{
			name: "custom paths", rel: "sql/up.sql", body: "INSERT INTO t VALUES (1);",
			params: pass.ParamSet{"paths": []string{"sql/**"}}, want: 1,
		},
		{
			name: "invalid glob reported",
			rel:  "db/migrations/001.sql",
			body: "SELECT 1;",
			params: pass.ParamSet{
				"paths": []string{"["},
			},
			want:    1,
			message: "invalid paths pattern",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(fileContext(t, testCase.rel, testCase.body, testCase.params))
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %+v", len(got), testCase.want, got)
			}
			if testCase.message != "" &&
				!strings.Contains(got[len(got)-1].Message, testCase.message) {
				t.Fatalf("message = %q, want %q", got[len(got)-1].Message, testCase.message)
			}
		})
	}
}

func TestAnalyzeNoSources(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %d findings, want 0", len(got))
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	if got := Describe(); got.ID != ID || got.Rule != "database" {
		t.Fatalf("descriptor = %+v", got)
	}
}

func fileContext(t *testing.T, rel, body string, params pass.ParamSet) *pass.Context {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx := &pass.Context{
		ProjectDir:   dir,
		Sources:      source.NewProvider(dir, source.NewSkipSet(source.DefaultSkipDirs())),
		ChangedFiles: []pass.FileChange{{Path: rel, Extension: filepath.Ext(rel)}},
	}
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{ID: {Params: params}},
		}
	}
	return ctx
}

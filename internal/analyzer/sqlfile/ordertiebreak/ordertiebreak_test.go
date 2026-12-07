package ordertiebreak

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func TestAnalyze_Flagged(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		body     string
		wantLine int
	}{
		{
			"one with limit and timestamp last",
			"-- name: GetLatest :one\nSELECT * FROM t WHERE a = $1\nORDER BY occurred_at DESC LIMIT 1;\n",
			3,
		},
		{
			"many with timestamp last",
			"-- name: ListT :many\nSELECT * FROM t\nORDER BY created_at;\n",
			3,
		},
		{
			"nulls last suffix",
			"-- name: ListT :many\nSELECT * FROM t ORDER BY updated_at DESC NULLS LAST;\n",
			2,
		},
		{
			"second query in file",
			"-- name: A :many\nSELECT * FROM t ORDER BY id;\n\n-- name: B :many\nSELECT * FROM t\nORDER BY created_at;\n",
			6,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(fileContext(t, testCase.body, nil))
			if len(got) != 1 || got[0].Line != testCase.wantLine {
				t.Fatalf("findings = %+v, want one at line %d", got, testCase.wantLine)
			}
			if !strings.Contains(got[0].Message, "tiebreak") {
				t.Fatalf("message = %q", got[0].Message)
			}
		})
	}
}

func TestAnalyze_Clean(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		body   string
		params pass.ParamSet
	}{
		{"id tiebreak", "-- name: L :many\nSELECT * FROM t ORDER BY created_at, id;\n", nil},
		{
			"qualified id",
			"-- name: L :many\nSELECT * FROM t ORDER BY t.created_at DESC, t.id DESC;\n",
			nil,
		},
		{"one without limit", "-- name: G :one\nSELECT * FROM t ORDER BY created_at;\n", nil},
		{
			"subquery order by",
			"-- name: L :many\nSELECT * FROM t WHERE x IN (SELECT x FROM u ORDER BY created_at LIMIT 3) ORDER BY id;\n",
			nil,
		},
		{
			"window order by",
			"-- name: L :many\nSELECT row_number() OVER (ORDER BY created_at) FROM t;\n",
			nil,
		},
		{
			"for update",
			"-- name: P :one\nSELECT * FROM t ORDER BY created_at LIMIT 1 FOR UPDATE;\n",
			nil,
		},
		{
			"skip locked",
			"-- name: P :many\nSELECT * FROM t ORDER BY created_at LIMIT 5 FOR UPDATE SKIP LOCKED;\n",
			nil,
		},
		{
			"claim name",
			"-- name: ClaimNext :one\nSELECT * FROM t ORDER BY created_at LIMIT 1;\n",
			nil,
		},
		{
			"exec",
			"-- name: Purge :exec\nDELETE FROM t WHERE id IN (SELECT id FROM t ORDER BY created_at LIMIT 5);\n",
			nil,
		},
		{
			"comment mentions order by",
			"-- name: L :many\nSELECT * FROM t -- ORDER BY created_at\n/* ORDER BY created_at */ ORDER BY id;\n",
			nil,
		},
		{
			"string mentions order by",
			"-- name: L :many\nSELECT 'ORDER BY created_at' FROM t;\n",
			nil,
		},
		{"no order by", "-- name: L :many\nSELECT * FROM t;\n", nil},
		{"non time last key", "-- name: L :many\nSELECT * FROM t ORDER BY name;\n", nil},
		{"no name header", "SELECT * FROM t ORDER BY created_at;\n", nil},
		{
			"custom unique column",
			"-- name: L :many\nSELECT * FROM t ORDER BY created_at, seq;\n",
			pass.ParamSet{paramUnique: []any{"seq"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(fileContext(t, testCase.body, testCase.params))
			if len(got) != 0 {
				t.Fatalf("got %d findings, want 0: %+v", len(got), got)
			}
		})
	}
}

func TestAnalyze_CleanBatchesAndLiterals(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		body   string
		params pass.ParamSet
	}{
		{"list due name", "-- name: ListDueRuns :many\nSELECT * FROM t ORDER BY resume_at;\n", nil},
		{
			"list stale name",
			"-- name: ListStaleRuns :many\nSELECT * FROM t ORDER BY updated_at;\n",
			nil,
		},
		{
			"list expired name",
			"-- name: ListExpiredRuns :many\nSELECT * FROM t ORDER BY created_at;\n",
			nil,
		},
		{
			"custom batch name",
			"-- name: ReapRuns :many\nSELECT * FROM t ORDER BY created_at;\n",
			pass.ParamSet{paramBatch: []any{"Reap*"}},
		},
		{
			"dollar quote hides order by",
			"-- name: L :many\nSELECT $$ ORDER BY created_at ( $$ FROM t;\n",
			nil,
		},
		{
			"escape string hides order by",
			"-- name: L :many\nSELECT E'it\\'s ORDER BY created_at (' FROM t;\n",
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(fileContext(t, testCase.body, testCase.params))
			if len(got) != 0 {
				t.Fatalf("got %d findings, want 0: %+v", len(got), got)
			}
		})
	}
}

func fileContext(t *testing.T, body string, params pass.ParamSet) *pass.Context {
	t.Helper()
	const rel = "db/queries/q.sql"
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

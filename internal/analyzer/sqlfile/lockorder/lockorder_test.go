package lockorder

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

type flaggedCase struct {
	name     string
	body     string
	wantLine int
}

type cleanCase struct {
	name   string
	body   string
	params pass.ParamSet
}

func TestAnalyze_FlaggedLockShapes(t *testing.T) {
	t.Parallel()

	testCases := []flaggedCase{
		{
			"any with for update",
			"-- name: LockContacts :many\nSELECT * FROM contact\nWHERE contact_id = ANY($1::uuid[])\nFOR UPDATE;\n",
			4,
		},
		{"in list", "-- name: L :many\nSELECT * FROM t WHERE id IN (1, 2) FOR UPDATE;\n", 2},
		{"range", "-- name: L :many\nSELECT * FROM t WHERE created_at < $1 FOR UPDATE;\n", 2},
		{
			"non unique parent column",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR UPDATE;\n",
			2,
		},
		{"no where", "-- name: L :many\nSELECT * FROM t FOR UPDATE;\n", 2},
		{
			"or of ids",
			"-- name: L :many\nSELECT * FROM t WHERE id = $1 OR id = $2 FOR UPDATE;\n",
			2,
		},
		{
			"for no key update",
			"-- name: L :many\nSELECT * FROM t WHERE id = ANY($1) FOR NO KEY UPDATE;\n",
			2,
		},
		{"for share", "-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR SHARE;\n", 2},
		{
			"for key share",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR KEY SHARE;\n",
			2,
		},
		{
			"order by non unique",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 ORDER BY created_at FOR UPDATE;\n",
			2,
		},
		{
			"nowait is not skip locked",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR UPDATE NOWAIT;\n",
			2,
		},
	}
	assertFlagged(t, testCases)
}

func TestAnalyze_FlaggedNestedAndMulti(t *testing.T) {
	t.Parallel()

	testCases := []flaggedCase{
		{
			"non unique equals scalar subquery",
			"-- name: L :many\nSELECT id FROM t WHERE logical_id = (SELECT logical_id FROM t WHERE id = $1) FOR UPDATE;\n",
			2,
		},
		{
			"lock inside a cte",
			"-- name: L :many\nWITH locked AS (\n  SELECT id FROM t WHERE parent_id = $1 FOR UPDATE\n)\nSELECT * FROM locked;\n",
			3,
		},
		{
			"lock inside a subquery",
			"-- name: L :exec\nUPDATE t SET x = 1 WHERE id IN (\n  SELECT id FROM t WHERE parent_id = $1 FOR UPDATE\n);\n",
			3,
		},
		{
			"outer order by does not order the inner lock",
			"-- name: L :many\nSELECT * FROM t WHERE id IN (\n  SELECT id FROM t WHERE parent_id = $1 FOR UPDATE\n) ORDER BY id;\n",
			3,
		},
		{
			"second query in file",
			"-- name: A :one\nSELECT * FROM t WHERE id = $1 FOR UPDATE;\n\n-- name: B :many\nSELECT * FROM t WHERE parent_id = $1\nFOR UPDATE;\n",
			6,
		},
	}
	assertFlagged(t, testCases)
}

func TestAnalyze_CleanOrderedOrSkipped(t *testing.T) {
	t.Parallel()

	testCases := []cleanCase{
		{
			"order by id",
			"-- name: L :many\nSELECT * FROM t WHERE id = ANY($1) ORDER BY id FOR UPDATE;\n",
			nil,
		},
		{
			"order by qualified id desc",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 ORDER BY t.id DESC FOR UPDATE;\n",
			nil,
		},
		{
			"order by time then id",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 ORDER BY created_at, id FOR UPDATE;\n",
			nil,
		},
		{
			"skip locked",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR UPDATE SKIP LOCKED;\n",
			nil,
		},
		{
			"skip locked with any",
			"-- name: L :many\nSELECT * FROM t WHERE id = ANY($1) FOR NO KEY UPDATE SKIP LOCKED;\n",
			nil,
		},
		{
			"skip locked of table",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 FOR UPDATE OF t SKIP LOCKED;\n",
			nil,
		},
		{
			"inner subquery ordered by id",
			"-- name: L :exec\nUPDATE t SET x = 1 WHERE id IN (\n  SELECT id FROM t WHERE parent_id = $1 ORDER BY id FOR UPDATE\n);\n",
			nil,
		},
		{
			"cte skip locked",
			"-- name: L :many\nWITH c AS (\n  SELECT id FROM t WHERE parent_id = $1 FOR UPDATE SKIP LOCKED\n)\nSELECT * FROM c;\n",
			nil,
		},
		{
			"custom unique order by",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 ORDER BY seq FOR UPDATE;\n",
			pass.ParamSet{paramUnique: []any{"seq"}},
		},
	}
	assertClean(t, testCases)
}

func TestAnalyze_CleanSingleRow(t *testing.T) {
	t.Parallel()

	testCases := []cleanCase{
		{"one row by id", "-- name: L :many\nSELECT * FROM t WHERE id = $1 FOR UPDATE;\n", nil},
		{
			"one row by qualified id",
			"-- name: L :many\nSELECT * FROM t WHERE t.id = sqlc.arg(id) FOR UPDATE;\n",
			nil,
		},
		{
			"one row by named param",
			"-- name: L :many\nSELECT * FROM t WHERE id = @id FOR NO KEY UPDATE;\n",
			nil,
		},
		{
			"one row by id and tenant",
			"-- name: L :many\nSELECT * FROM t WHERE id = $1 AND tenant_id = $2 FOR SHARE;\n",
			nil,
		},
		{
			"limit one",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 LIMIT 1 FOR UPDATE;\n",
			nil,
		},
		{
			"unique equals scalar subquery",
			"-- name: L :exec\nSELECT 1 FROM t WHERE id = (SELECT m.t_id FROM m WHERE m.id = $1) FOR UPDATE;\n",
			nil,
		},
		{
			"one command is one row",
			"-- name: L :one\nSELECT * FROM t WHERE key = $1 FOR KEY SHARE;\n",
			nil,
		},
		{
			"custom unique column",
			"-- name: L :many\nSELECT * FROM t WHERE seq = $1 FOR UPDATE;\n",
			pass.ParamSet{paramUnique: []any{"seq"}},
		},
	}
	assertClean(t, testCases)
}

func TestAnalyze_CleanNoLockToJudge(t *testing.T) {
	t.Parallel()

	testCases := []cleanCase{
		{"no lock", "-- name: L :many\nSELECT * FROM t WHERE id = ANY($1);\n", nil},
		{
			"line comment",
			"-- name: L :many\nSELECT * FROM t WHERE parent_id = $1 -- FOR UPDATE\n;\n",
			nil,
		},
		{
			"block comment",
			"-- name: L :many\nSELECT * FROM t /* FOR UPDATE */ WHERE parent_id = $1;\n",
			nil,
		},
		{
			"string",
			"-- name: L :many\nSELECT 'FOR UPDATE' FROM t WHERE parent_id = $1;\n",
			nil,
		},
		{
			"dollar quote",
			"-- name: L :many\nSELECT $$ FOR UPDATE ( $$ FROM t WHERE parent_id = $1;\n",
			nil,
		},
		{
			"escape string",
			"-- name: L :many\nSELECT E'it\\'s FOR UPDATE (' FROM t WHERE parent_id = $1;\n",
			nil,
		},
		{"no name header", "SELECT * FROM t WHERE parent_id = $1 FOR UPDATE;\n", nil},
	}
	assertClean(t, testCases)
}

func TestAnalyze_CustomUniqueDropsID(t *testing.T) {
	t.Parallel()

	body := "-- name: L :many\nSELECT * FROM t WHERE id = $1 FOR UPDATE;\n"
	params := pass.ParamSet{paramUnique: []any{"seq"}}
	got := NewAnalyzer().Analyze(fileContext(t, body, params))
	if len(got) != 1 {
		t.Fatalf("got %d findings, want 1: %+v", len(got), got)
	}
}

func assertFlagged(t *testing.T, testCases []flaggedCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := NewAnalyzer().Analyze(fileContext(t, testCase.body, nil))
			if len(got) != 1 || got[0].Line != testCase.wantLine {
				t.Fatalf("findings = %+v, want one at line %d", got, testCase.wantLine)
			}
			if !strings.Contains(got[0].Message, "ORDER BY id") ||
				!strings.Contains(got[0].Message, "SKIP LOCKED") {
				t.Fatalf("message = %q", got[0].Message)
			}
		})
	}
}

func assertClean(t *testing.T, testCases []cleanCase) {
	t.Helper()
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

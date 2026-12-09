package tablefile

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sqlsyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type row struct {
	File, Message string
	Line          int
}

const twoTables = "CREATE TABLE lead (id int);\n\nCREATE TABLE \"public\".\"deal\" (id int);\n"

type analyzeCase struct {
	name   string
	path   string
	body   string
	params pass.ParamSet
	want   []row
}

func flaggedCases() []analyzeCase {
	const message = "file creates 2 tables (lead, public.deal); keep one table per file"
	return []analyzeCase{
		{
			name: "schema dir file with two tables",
			path: "db/schema/lead.sql",
			body: twoTables,
			want: []row{{File: "db/schema/lead.sql", Line: 3, Message: message}},
		},
		{
			name: "single schema.sql with two tables",
			path: "database/schema.sql",
			body: twoTables,
			want: []row{{File: "database/schema.sql", Line: 3, Message: message}},
		},
		{
			name: "quoted name differs from unquoted by case",
			path: "db/schema/lead.sql",
			body: "CREATE TABLE \"Lead\" (id int);\nCREATE TABLE lead (id int);\n",
			want: []row{{
				File: "db/schema/lead.sql", Line: 2,
				Message: "file creates 2 tables (Lead, lead); keep one table per file",
			}},
		},
		{
			name:   "custom paths",
			path:   "sql/tables/all.sql",
			body:   twoTables,
			params: pass.ParamSet{"paths": []string{"sql/tables/**"}},
			want:   []row{{File: "sql/tables/all.sql", Line: 3, Message: message}},
		},
		{
			name:   "invalid glob reported",
			path:   "db/schema/lead.sql",
			body:   "CREATE TABLE lead (id int);",
			params: pass.ParamSet{"paths": []string{"["}},
			want: []row{{
				File:    ".pulsarules.yaml",
				Message: `invalid paths pattern "[": compile glob "[": syntax error in pattern`,
			}},
		},
	}
}

func quietCases() []analyzeCase {
	return []analyzeCase{
		{
			name: "one table with its indexes",
			path: "db/schema/lead.sql",
			body: "CREATE TABLE lead (id int);\nCREATE INDEX lead_idx ON lead (id);\n" +
				"ALTER TABLE lead ADD COLUMN x int;\n",
		},
		{
			name: "same table created twice counts once",
			path: "db/schemas/lead.sql",
			body: "CREATE TABLE IF NOT EXISTS lead (id int);\nCREATE TABLE LEAD (id int);\n",
		},
		{name: "migration may create several", path: "db/migrations/0001.sql", body: twoTables},
		{
			name: "migration under a schema dir is excluded",
			path: "db/schema/migrations/0001.sql",
			body: twoTables,
		},
		{name: "query file is not judged", path: "db/queries/lead.sql", body: twoTables},
		{
			name:   "custom exclude",
			path:   "db/schema/legacy.sql",
			body:   twoTables,
			params: pass.ParamSet{"exclude": []string{"**/legacy.sql"}},
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	testCases := slices.Concat(flaggedCases(), quietCases())
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := rows(NewAnalyzer().Analyze(
				sqlContext(testCase.path, testCase.body, testCase.params)))
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("Analyze() = %+v, want %+v", got, testCase.want)
			}
		})
	}
}

func TestAnalyzeNoSyntax(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %d findings, want 0", len(got))
	}
}

func TestDescribe(t *testing.T) {
	t.Parallel()

	type key struct {
		ID, Rule string
		Needs    syntax.Caps
	}
	got := Describe()
	if gotKey, want := (key{got.ID, got.Rule, got.Needs}), (key{ID, "database", syntax.CapStatements}); gotKey != want {
		t.Fatalf("descriptor key = %+v, want %+v", gotKey, want)
	}
	if !slices.Equal(got.Languages, []language.ID{language.SQL}) {
		t.Fatalf("languages = %v", got.Languages)
	}
	if !slices.Equal(got.ParamNames(), []string{"paths", "exclude"}) {
		t.Fatalf("params = %v", got.ParamNames())
	}
}

func sqlContext(path, body string, params pass.ParamSet) *pass.Context {
	ctx := &pass.Context{
		ChangedFiles: []pass.FileChange{{Path: path, Extension: filepath.Ext(path)}},
		Syntax: syntax.NewCache([]syntax.Provider{sqlsyntax.New()}, syntax.Corpus{
			Sources: []syntax.Source{{Path: path}},
			Read:    func(string) ([]byte, bool) { return []byte(body), true },
		}),
	}
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{
			Analyzers: map[string]pass.AnalyzerConfig{ID: {Enabled: true, Params: params}},
		}
	}
	return ctx
}

func rows(findings []finding.Finding) []row {
	out := make([]row, 0, len(findings))
	for _, found := range findings {
		out = append(out, row{File: found.File, Message: found.Message, Line: found.Line})
	}
	return out
}

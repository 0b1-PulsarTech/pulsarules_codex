package assertionposition

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func analyzeSource(t *testing.T, change pass.FileChange, src string, params pass.ParamSet) int {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(change.Path, []byte(src)); err != nil {
		t.Fatal(err)
	}
	change.Extension = ".go"
	return len(NewAnalyzer().Analyze(&pass.Context{
		ASTCache:     cache,
		ChangedFiles: []pass.FileChange{change},
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	}))
}

type testCase struct {
	name   string
	change pass.FileChange
	src    string
	params pass.ParamSet
	want   int
}

func analyzeCases() []testCase {
	return append(placementCases(), skippedCases()...)
}

func placementCases() []testCase {
	const header = "package a\n\nimport \"io\"\n\n"
	on := pass.ParamSet{"enabled": true}
	return []testCase{
		{
			"assertion first is fine",
			pass.FileChange{Path: "a.go"},
			header + "var _ io.Reader = (*T)(nil)\n\ntype T struct{}\n", on, 0,
		},
		{
			"assertion after a type is flagged",
			pass.FileChange{Path: "a.go"},
			header + "type T struct{}\n\nvar _ io.Reader = (*T)(nil)\n", on, 1,
		},
		{
			"grouped assertions first are fine",
			pass.FileChange{Path: "a.go"},
			header + "var (\n\t_ io.Reader = (*T)(nil)\n\t_ io.Writer = (*T)(nil)\n)\n\ntype T struct{}\n",
			on,
			0,
		},
		{
			"consecutive leading assertions are fine",
			pass.FileChange{Path: "a.go"},
			header + "var _ io.Reader = (*T)(nil)\nvar _ io.Writer = (*T)(nil)\n\ntype T struct{}\n",
			on,
			0,
		},
		{
			"assertion after a func is flagged",
			pass.FileChange{Path: "a.go"},
			header + "func Run() {}\n\nvar _ io.Reader = (*T)(nil)\n\ntype T struct{}\n", on, 1,
		},
		{
			"mixed group counts as another declaration",
			pass.FileChange{Path: "a.go"},
			header + "var (\n\t_     io.Reader = (*T)(nil)\n\tother           = 1\n)\n\nvar _ io.Writer = (*T)(nil)\n\ntype T struct{}\n",
			on,
			1,
		},
		{
			"typed blank without value is not an assertion",
			pass.FileChange{Path: "a.go"},
			header + "type T struct{}\n\nvar _ io.Reader\n", on, 0,
		},
		{
			"no assertion is fine",
			pass.FileChange{Path: "a.go"},
			header + "type T struct{}\n", on, 0,
		},
		{
			"named var is not an assertion",
			pass.FileChange{Path: "a.go"},
			header + "type T struct{}\n\nvar reader io.Reader = (*T)(nil)\n", on, 0,
		},
		{
			"no imports, assertion first",
			pass.FileChange{Path: "a.go"},
			"package a\n\nvar _ I = (*T)(nil)\n\ntype I interface{}\ntype T struct{}\n", on, 0,
		},
	}
}

func skippedCases() []testCase {
	const header = "package a\n\nimport \"io\"\n\n"
	on := pass.ParamSet{"enabled": true}
	return []testCase{
		{
			"idle when not enabled",
			pass.FileChange{Path: "a.go"},
			header + "type T struct{}\n\nvar _ io.Reader = (*T)(nil)\n", nil, 0,
		},
		{
			"test file skipped",
			pass.FileChange{Path: "a_test.go", IsTest: true},
			header + "type T struct{}\n\nvar _ io.Reader = (*T)(nil)\n", on, 0,
		},
		{
			"test support tree skipped",
			pass.FileChange{Path: "tests/seed/a.go"},
			header + "type T struct{}\n\nvar _ io.Reader = (*T)(nil)\n", on, 0,
		},
		{
			"generated skipped",
			pass.FileChange{Path: "a.go", Generated: true},
			header + "type T struct{}\n\nvar _ io.Reader = (*T)(nil)\n", on, 0,
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := analyzeSource(
				t,
				testCase.change,
				testCase.src,
				testCase.params,
			); got != testCase.want {
				t.Fatalf("got %d findings, want %d", got, testCase.want)
			}
		})
	}
}

func TestAnalyze_NoCache(t *testing.T) {
	t.Parallel()

	if got := NewAnalyzer().Analyze(&pass.Context{}); len(got) != 0 {
		t.Fatalf("got %d findings, want 0", len(got))
	}
}

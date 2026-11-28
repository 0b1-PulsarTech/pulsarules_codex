package forbiddenimport

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
)

func analyze(
	t *testing.T, change pass.FileChange, source string, params pass.ParamSet,
) []finding.Finding {
	t.Helper()

	cache := astcache.New()
	if _, err := cache.Parse(change.Path, []byte(source)); err != nil {
		t.Fatal(err)
	}
	change.Extension = ".go"
	return NewAnalyzer().Analyze(&pass.Context{
		ASTCache:     cache,
		ChangedFiles: []pass.FileChange{change},
		Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}},
	})
}

type testCase struct {
	name     string
	change   pass.FileChange
	source   string
	params   pass.ParamSet
	wantLine int
	want     int
}

func analyzeCases() []testCase {
	const regexpSource = "package a\n\nimport (\n\t\"fmt\"\n\t\"regexp\"\n)\n\nvar _ = fmt.Sprint\n"
	regexpParams := pass.ParamSet{"imports": []any{"regexp"}}
	return []testCase{
		{"regexp flagged", pass.FileChange{Path: "a.go"}, regexpSource, regexpParams, 5, 1},
		{"idle without params", pass.FileChange{Path: "a.go"}, regexpSource, nil, 0, 0},
		{
			"other import is fine",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport \"strings\"\n\nvar _ = strings.ToLower\n", regexpParams, 0, 0,
		},
		{
			"aliased import flagged",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport re \"regexp\"\n\nvar _ = re.MustCompile\n", regexpParams, 3, 1,
		},
		{
			"blank import flagged",
			pass.FileChange{Path: "a.go"},
			"package a\n\nimport _ \"regexp\"\n", regexpParams, 3, 1,
		},
		{
			"test file allowed by default",
			pass.FileChange{Path: "a_test.go", IsTest: true},
			regexpSource,
			regexpParams,
			0,
			0,
		},
		{
			"test file flagged when disallowed",
			pass.FileChange{Path: "a_test.go", IsTest: true},
			regexpSource,
			pass.ParamSet{"imports": []any{"regexp"}, "allow_tests": false},
			5, 1,
		},
		{
			"generated skipped",
			pass.FileChange{Path: "a.go", Generated: true},
			regexpSource,
			regexpParams,
			0,
			0,
		},
	}
}

func TestAnalyze(t *testing.T) {
	t.Parallel()

	for _, testCase := range analyzeCases() {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := analyze(t, testCase.change, testCase.source, testCase.params)
			if len(got) != testCase.want {
				t.Fatalf("got %d findings, want %d: %v", len(got), testCase.want, got)
			}
			if testCase.want == 0 {
				return
			}
			if got[0].Line != testCase.wantLine || !strings.Contains(got[0].Message, "regexp") {
				t.Fatalf("finding = %+v, want line %d naming regexp", got[0], testCase.wantLine)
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

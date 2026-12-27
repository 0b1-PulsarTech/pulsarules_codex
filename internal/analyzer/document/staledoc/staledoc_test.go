package staledoc

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/source"
)

func ownersOf(docs ...any) map[string]any {
	return map[string]any{"owners": []any{map[string]any{"code": []any{"cmd/**"}, "docs": docs}}}
}

func TestAnalyzer_Analyze(t *testing.T) {
	t.Parallel()

	const stale = "cmd/a.go: this code changed and docs/cli.md, which describes it, did not"
	code := pass.FileChange{Path: "cmd/a.go", Extension: ".go"}
	page := pass.FileChange{Path: "docs/cli.md", Extension: ".md"}
	with := func(id string) bool { return id == "documentation" }
	without := func(string) bool { return false }
	testCases := []struct {
		name        string
		isInstalled func(string) bool
		params      map[string]any
		changed     []pass.FileChange
		want        []string
	}{
		{
			"the page stayed as it was",
			with,
			ownersOf("docs/cli.md"),
			[]pass.FileChange{code},
			[]string{stale},
		},
		{
			"the page changed too",
			with,
			ownersOf("./docs/cli.md"),
			[]pass.FileChange{code, page},
			nil,
		},
		{
			"one of two pages changed", with, ownersOf("docs/cli.md", "docs/other.md"),
			[]pass.FileChange{code, page},
			nil,
		},
		{
			"other code changed",
			with,
			ownersOf("docs/cli.md"),
			[]pass.FileChange{{Path: "lib/a.go"}},
			nil,
		},
		{
			"only a test changed", with, ownersOf("docs/cli.md"),
			[]pass.FileChange{{Path: "cmd/a_test.go", IsTest: true}},
			nil,
		},
		{
			"only generated code changed", with, ownersOf("docs/cli.md"),
			[]pass.FileChange{{Path: "cmd/a.pb.go", Generated: true}},
			nil,
		},
		{
			"the page is missing", with, ownersOf("docs/gone.md"),
			[]pass.FileChange{code},
			[]string{"cmd/a.go: the page docs/gone.md that describes this code does not exist"},
		},
		{"no map", with, nil, []pass.FileChange{code}, nil},
		{
			"the skill is not installed",
			without,
			ownersOf("docs/cli.md"),
			[]pass.FileChange{code},
			nil,
		},
		{
			"installed skills are unknown",
			nil,
			ownersOf("docs/cli.md"),
			[]pass.FileChange{code},
			nil,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			tree := fstest.MapFS{"docs/cli.md": {}, "docs/other.md": {}, "cmd/a.go": {}}
			ctx := &pass.Context{
				Sources:      source.NewFSProvider(tree, "", source.NewSkipSet(nil)),
				ChangedFiles: testCase.changed,
				Config: &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
					ID: {Enabled: true, Params: testCase.params},
				}},
			}
			var got []string
			for _, hit := range NewAnalyzer(testCase.isInstalled).Analyze(ctx) {
				if !hit.IsAboutChange {
					t.Errorf("finding %+v can be hidden by the merge base", hit)
				}
				if isStale := strings.HasSuffix(hit.Message, "did not"); hit.IsReminder != isStale {
					t.Errorf("finding %+v: IsReminder = %v, want %v", hit, hit.IsReminder, isStale)
				}
				got = append(got, hit.File+": "+hit.Message)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("Analyze() = %q, want %q", got, testCase.want)
			}
		})
	}
}

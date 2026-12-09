package command

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type rowKey struct {
	id         string
	lang       language.ID
	format     string
	scope      builtinScope
	skipSvelte bool
}

func TestBuiltins_Rows(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		id         string
		lang       language.ID
		format     string
		run        []string
		scope      builtinScope
		skipSvelte bool
	}{
		{
			"ruff", language.Python, "ruff-check-json",
			[]string{"ruff", "check", "--output-format=json", "."},
			scopeRoot, false,
		},
		{
			"tsgo", language.TypeScript, "tsc-text",
			[]string{"tsgo", "--noEmit", "--pretty", "false"},
			scopeDir, true,
		},
		{
			"biome-lint", language.TypeScript, "biome-json",
			[]string{
				"biome", "lint", "--reporter=json", "--skip=correctness/noUnusedVariables",
				"--skip=correctness/noUnusedImports", ".",
			},
			scopeDir, false,
		},
		{
			"sqruff", language.SQL, "sqruff-json",
			[]string{"sqruff", "lint", "--format=json", "."},
			scopeDir, false,
		},
	}
	rows := builtins()
	if len(rows) != len(testCases) {
		t.Fatalf("got %d rows, want %d", len(rows), len(testCases))
	}
	for index, testCase := range testCases {
		t.Run(testCase.id, func(t *testing.T) {
			t.Parallel()

			row := rows[index]
			got := rowKey{row.id, row.lang, row.format, row.scope, row.skipSvelte}
			want := rowKey{
				testCase.id, testCase.lang, testCase.format, testCase.scope, testCase.skipSvelte,
			}
			if got != want || !slices.Equal(row.run, testCase.run) {
				t.Fatalf("got %+v, want %+v", row, testCase)
			}
			if len(language.Extensions(row.lang)) == 0 {
				t.Fatalf("language %s has no trigger extensions", row.lang)
			}
		})
	}
}

func TestDefaultIDs_FollowRows(t *testing.T) {
	t.Parallel()

	want := make([]string, 0, len(builtins()))
	for _, row := range builtins() {
		want = append(want, row.id)
	}
	if got := DefaultIDs(); !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestBiomeEntries_NestedConfigs(t *testing.T) {
	t.Parallel()

	biomeEntry := func(dir string) pass.DelegatedCommand {
		return builtins()[2].command(dir)
	}
	typescript := []pass.FileChange{{Path: "src/a.ts", Extension: ".ts"}}
	testCases := []tsgoEntriesCase{
		{
			name:  "a nested config extending the root runs once at the root",
			files: []string{"biome.json", "pkg/a/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{}, want: []pass.DelegatedCommand{biomeEntry("")},
		},
		{
			name:  "separate roots each run",
			files: []string{"web/biome.json", "svc/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{},
			want:   []pass.DelegatedCommand{biomeEntry("svc"), biomeEntry("web")},
		},
		{
			name:  "a config two levels below an outer config is skipped",
			files: []string{"web/biome.json", "web/pkg/deep/biome.json"}, changed: typescript,
			config: &pass.AnalysisConfig{}, want: []pass.DelegatedCommand{biomeEntry("web")},
		},
	}
	runTsgoEntries(t, testCases)
}

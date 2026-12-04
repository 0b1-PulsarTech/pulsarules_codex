package command

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func noFiles() listing { return nil }

func tsgoEntry(dir string) pass.DelegatedCommand {
	return pass.DelegatedCommand{
		ID: "tsgo", Dir: dir, Format: "tsc-text",
		Run: []string{"tsgo", "--noEmit", "--pretty", "false"},
	}
}

func sameEntry(left, right pass.DelegatedCommand) bool {
	type key struct{ id, dir, format, run string }
	keyOf := func(entry pass.DelegatedCommand) key {
		return key{entry.ID, entry.Dir, entry.Format, strings.Join(entry.Run, " ")}
	}
	return keyOf(left) == keyOf(right)
}

func TestTsgoEntries(t *testing.T) {
	t.Parallel()

	typescript := []pass.FileChange{{Path: "src/a.ts", Extension: ".ts"}}
	own := pass.DelegatedCommand{ID: "own", Dir: "web", Format: "tsc-text"}
	testCases := []struct {
		name    string
		files   []string
		config  *pass.AnalysisConfig
		changed []pass.FileChange
		want    []pass.DelegatedCommand
	}{
		{
			name: "root tsconfig", files: []string{"tsconfig.json"}, changed: typescript,
			config: &pass.AnalysisConfig{}, want: []pass.DelegatedCommand{tsgoEntry("")},
		},
		{
			name:  "nested tsconfigs",
			files: []string{"web/tsconfig.json", "svc/tsconfig.json"}, changed: typescript,
			config: &pass.AnalysisConfig{},
			want:   []pass.DelegatedCommand{tsgoEntry("svc"), tsgoEntry("web")},
		},
		{
			name: "no tsconfig", files: []string{"src/a.ts"}, changed: typescript,
			config: &pass.AnalysisConfig{},
		},
		{
			name: "no typescript change", files: []string{"tsconfig.json"},
			changed: []pass.FileChange{{Path: "a.go", Extension: ".go"}},
			config:  &pass.AnalysisConfig{},
		},
		{
			name: "only a deleted typescript file", files: []string{"tsconfig.json"},
			changed: []pass.FileChange{{Path: "a.ts", Extension: ".ts", Deleted: true}},
			config:  &pass.AnalysisConfig{},
		},
		{
			name:  "svelte project is left to svelte-check",
			files: []string{"tsconfig.json", "svelte.config.js"}, changed: typescript,
			config: &pass.AnalysisConfig{},
		},
		{
			name:  "switched off",
			files: []string{"tsconfig.json"}, changed: typescript,
			config: &pass.AnalysisConfig{
				Analyzers: map[string]pass.AnalyzerConfig{"tsgo": {Enabled: false}},
			},
		},
		{
			name:  "configured tsc entry on the same dir",
			files: []string{"web/tsconfig.json"}, changed: typescript,
			config: &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{own}},
		},
		{
			name:  "configured tsc entry on another dir",
			files: []string{"web/tsconfig.json", "svc/tsconfig.json"}, changed: typescript,
			config: &pass.AnalysisConfig{Delegated: []pass.DelegatedCommand{own}},
			want:   []pass.DelegatedCommand{tsgoEntry("svc")},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			listed := listing{}
			for _, file := range testCase.files {
				listed[file] = struct{}{}
			}
			got := tsgoEntries(testCase.config, testCase.changed, func() listing { return listed })
			if !slices.EqualFunc(got, testCase.want, sameEntry) {
				t.Fatalf("got %+v, want %+v", got, testCase.want)
			}
		})
	}
}

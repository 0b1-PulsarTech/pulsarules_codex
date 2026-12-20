package golangcilint

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestAnalyzer_RunsOnlyWhereTheProjectHasGo(t *testing.T) {
	t.Parallel()

	hasGo := func(id language.ID) bool { return id == language.Go }
	hasDart := func(id language.ID) bool { return id == language.Dart }
	testCases := []struct {
		name      string
		isPresent bool
		probe     func(language.ID) bool
		wantRan   bool
		wantNot   []finding.Unavailable
	}{
		{name: "no go files, binary missing: silent", probe: hasDart},
		{name: "no go files, binary present: not run", isPresent: true, probe: hasDart},
		{
			name: "go present, binary missing: reported", probe: hasGo,
			wantNot: []finding.Unavailable{{Analyzer: ID, Reason: "binary not found"}},
		},
		{name: "go present, binary present: runs", isPresent: true, probe: hasGo, wantRan: true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			stub, marker := filepath.Join(dir, "golangci-lint"), filepath.Join(dir, "ran")
			if testCase.isPresent {
				writeStub(t, stub, "#!/bin/sh\ntouch "+marker+"\nprintf '{}'\n")
			}
			ctx := &pass.Context{ProjectDir: t.TempDir(), HasLanguage: testCase.probe}
			NewAnalyzer(stub, withoutVXC()).Analyze(ctx)
			if got := ctx.NotRun.Items(); !slices.Equal(got, testCase.wantNot) {
				t.Errorf("NotRun = %v, want %v", got, testCase.wantNot)
			}
			_, err := os.Stat(marker)
			if ran := err == nil; ran != testCase.wantRan {
				t.Errorf("ran = %v, want %v", ran, testCase.wantRan)
			}
		})
	}
}

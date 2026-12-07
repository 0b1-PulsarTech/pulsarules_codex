package formatdrift

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestAvailable_SkipsFormattersWithoutTheirLanguage(t *testing.T) {
	testCases := []struct {
		name    string
		command string
		has     language.ID
		want    []finding.Unavailable
	}{
		{name: "dart without dart files is silent", command: "dart", has: language.Go},
		{
			name: "dart with dart files is reported", command: "dart", has: language.Dart,
			want: []finding.Unavailable{{Analyzer: ID, Reason: "binary not found: dart"}},
		},
		{name: "ruff without python files is silent", command: "ruff", has: language.Go},
		{
			name: "ruff with python files is reported", command: "ruff", has: language.Python,
			want: []finding.Unavailable{{Analyzer: ID, Reason: "binary not found: ruff"}},
		},
		{name: "gofumpt without go files is silent", command: "gofumpt", has: language.Dart},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Setenv("PATH", t.TempDir())
			ctx := &pass.Context{
				HasLanguage: func(id language.ID) bool { return id == testCase.has },
			}
			if got := available(ctx, [][]string{{testCase.command}}); len(got) != 0 {
				t.Fatalf("available = %v, want none", got)
			}
			if got := ctx.NotRun.Items(); !slices.Equal(got, testCase.want) {
				t.Errorf("NotRun = %v, want %v", got, testCase.want)
			}
		})
	}
}

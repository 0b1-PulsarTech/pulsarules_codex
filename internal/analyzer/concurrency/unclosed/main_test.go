package unclosed

import (
	"os"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/vcstest"
)

type spotCase struct {
	name, path, content string
	want                []string
}

func TestMain(m *testing.M) {
	vcstest.Scrub()
	if tssyntax.RunChild(os.Args, os.Exit) || treesyntax.RunChild(os.Args, os.Exit) {
		return
	}
	os.Exit(m.Run())
}

func runSpots(t *testing.T, testCases []spotCase) {
	t.Helper()
	runIn(t, langfixture.Context, testCases)
}

func runIn(
	t *testing.T,
	contextOf func(*testing.T, map[string]string) *pass.Context,
	testCases []spotCase,
) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			ctx := contextOf(t, map[string]string{testCase.path: testCase.content})
			got := langfixture.Spots(NewAnalyzer().Analyze(ctx))
			if !slices.Equal(got, testCase.want) {
				t.Errorf("findings = %v, want %v", got, testCase.want)
			}
		})
	}
}

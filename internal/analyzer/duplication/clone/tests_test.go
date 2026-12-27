package clone

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/langfixture"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func goSpotsWith(t *testing.T, files map[string]string, params pass.ParamSet) []string {
	t.Helper()

	ctx := goContext(files)
	if params != nil {
		ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
			ID: {Enabled: true, Params: params},
		}}
	}
	return langfixture.Spots(NewAnalyzer().Analyze(ctx))
}

func TestAnalyze_TestsNeedThreeUnits(t *testing.T) {
	t.Parallel()

	const gitIn = "func gitIn(value string) string { return \"git \" + value + \" done\" }\n"
	testCases := []struct {
		name   string
		files  map[string]string
		params pass.ParamSet
		want   []string
	}{
		{
			name:  "two test packages stay quiet",
			files: goTestCopiesOf(gitIn, "aa", "bb"),
		},
		{
			name:  "three test packages are flagged",
			files: goTestCopiesOf(gitIn, "aa", "bb", "cc"),
			want:  []string{"aa/aa_test.go:3", "bb/bb_test.go:3", "cc/cc_test.go:3"},
		},
		{
			name:   "min_test_packages raises the floor",
			files:  goTestCopiesOf(gitIn, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_test_packages": 4},
		},
		{
			name:   "min_test_packages zero disables tests",
			files:  goTestCopiesOf(gitIn, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_test_packages": 0},
		},
		{
			name:   "min_packages zero disables everything",
			files:  goTestCopiesOf(gitIn, "aa", "bb", "cc"),
			params: pass.ParamSet{"min_packages": 0},
		},
		{
			name: "production and test copies stay apart",
			files: map[string]string{
				"prod/prod.go":  packageGo("prod", gitIn),
				"aa/aa_test.go": "package aa\n\n" + gitIn,
				"bb/bb_test.go": "package bb\n\n" + gitIn,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := goSpotsWith(t, testCase.files, testCase.params)
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

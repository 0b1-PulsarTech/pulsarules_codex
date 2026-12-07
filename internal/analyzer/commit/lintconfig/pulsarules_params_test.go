package lintconfig

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs"
)

func overrideOf(files, params string) string {
	return "overrides:\n  - files: " + files + "\n    analyzers:\n      complexity:\n" + params
}

type paramCase struct {
	name       string
	base       string
	staged     string
	wantWeak   []string
	wantNarrow []string
}

func TestPulsarulesWeakened_Params(t *testing.T) {
	t.Parallel()

	const five = "        params: {max_params: 5}\n"
	const one = "overrides[internal/acme/api.go].complexity: "
	testCases := []paramCase{
		{
			name:       "one explicit file raising a number is narrow",
			staged:     overrideOf("[internal/acme/api.go]", five),
			wantNarrow: []string{one + "raises max_params to 5 for internal/acme/api.go"},
		},
		{
			name:       "raising an existing per-file number is narrow",
			base:       overrideOf("[internal/acme/api.go]", "        params: {max_params: 4}\n"),
			staged:     overrideOf("[internal/acme/api.go]", five),
			wantNarrow: []string{one + "raises max_params to 5 for internal/acme/api.go"},
		},
		{
			name:   "lowering a per-file number is not reported",
			base:   overrideOf("[internal/acme/api.go]", "        params: {max_params: 6}\n"),
			staged: overrideOf("[internal/acme/api.go]", five),
		},
		{
			name:   "an unchanged number is not reported",
			base:   overrideOf("[internal/acme/api.go]", five),
			staged: overrideOf("[internal/acme/api.go]", five),
		},
		{
			name:       "a new glob value has no known default and is info",
			staged:     overrideOf("[internal/acme/**]", five),
			wantNarrow: []string{"overrides[internal/acme/**].complexity: sets max_params to 5"},
		},
		{
			name:     "raising an existing glob value is a weakening",
			base:     overrideOf("[internal/acme/**]", "        params: {max_params: 4}\n"),
			staged:   overrideOf("[internal/acme/**]", five),
			wantWeak: []string{"overrides[internal/acme/**].complexity: raises max_params to 5"},
		},
		{
			name:     "two files raising an existing value is a weakening",
			base:     overrideOf("[a.go, b.go]", "        params: {max_params: 4}\n"),
			staged:   overrideOf("[a.go, b.go]", five),
			wantWeak: []string{"overrides[a.go,b.go].complexity: raises max_params to 5"},
		},
		{
			name:   "a project-wide lowering is not reported",
			base:   "analyzers:\n  complexity:\n    params: {max_params: 6}\n",
			staged: "analyzers:\n  complexity:\n    params: {max_params: 5}\n",
		},
		{
			name:   "a text param is not a threshold",
			staged: overrideOf("[a.go]", "        params: {extensions: ['.go']}\n"),
		},
		{
			name:   "a disabled file reports the disable only",
			staged: overrideOf("[a.go]", "        enabled: false\n"+five),
			wantWeak: []string{
				"overrides[a.go].complexity: disables the analyzer",
			},
		},
	}
	runParamCases(t, testCases)
}

func runParamCases(t *testing.T, testCases []paramCase) {
	t.Helper()
	runParamCasesWith(t, paramJudge{}, testCases)
}

func runParamCasesWith(t *testing.T, judge paramJudge, testCases []paramCase) {
	t.Helper()
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			weak, narrow, err := judge.weakened(testCase.base, testCase.staged)
			if err != nil {
				t.Fatalf("err = %v", err)
			}
			if !slices.Equal(weak, testCase.wantWeak) {
				t.Fatalf("weakened = %q, want %q", weak, testCase.wantWeak)
			}
			if !slices.Equal(narrow, testCase.wantNarrow) {
				t.Fatalf("narrow = %q, want %q", narrow, testCase.wantNarrow)
			}
		})
	}
}

func TestPulsarulesWeakened_GlobalParams(t *testing.T) {
	t.Parallel()

	testCases := []paramCase{
		{
			name:       "a new stricter global value is not a weakening",
			staged:     "analyzers:\n  complexity:\n    params: {max_params: 3}\n",
			wantNarrow: []string{"analyzers.complexity: sets max_params to 3"},
		},
		{
			name:       "a new looser global value is info when the default is unknown",
			staged:     "analyzers:\n  complexity:\n    params: {max_params: 9}\n",
			wantNarrow: []string{"analyzers.complexity: sets max_params to 9"},
		},
		{
			name:     "an existing global value raised is a weakening",
			base:     "analyzers:\n  complexity:\n    params: {max_params: 4}\n",
			staged:   "analyzers:\n  complexity:\n    params: {max_params: 5}\n",
			wantWeak: []string{"analyzers.complexity: raises max_params to 5"},
		},
	}
	runParamCases(t, testCases)
}

func TestAnalyzer_NarrowExceptionIsInfo(t *testing.T) {
	t.Parallel()

	const params = "        params: {max_params: 5}\n"
	repo := fakeRepo{
		numstat: []vcs.NumstatEntry{{Path: ".pulsarules.yaml", Added: 1}},
		head:    map[string]string{},
		staged: map[string]string{
			".pulsarules.yaml": overrideOf("[internal/acme/api.go]", params),
		},
	}
	findings := NewAnalyzer(repo).Analyze(nil)
	if len(findings) != 1 {
		t.Fatalf("got %d findings %v, want 1", len(findings), findings)
	}
	if findings[0].Severity != finding.SeverityInfo {
		t.Fatalf("severity = %v, want info", findings[0].Severity)
	}
	for _, want := range []string{"internal/acme/api.go", "max_params"} {
		if !strings.Contains(findings[0].Message, want) {
			t.Fatalf("message %q does not name %q", findings[0].Message, want)
		}
	}
}

package cliexit

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name         string
		raw          pass.ParamSet
		wantAllowed  []int
		wantPaths    []string
		wantProblems int
	}{
		{"defaults", nil, []int{0, 1, 2}, []string{"cmd/x/main.go", "!internal/x.go"}, 0},
		{
			"configured",
			pass.ParamSet{paramAllowed: []any{3}, paramPaths: []any{"tools/**"}},
			[]int{3},
			[]string{"tools/a.go", "!cmd/x/main.go"},
			0,
		},
		{"bad entry keeps the default", pass.ParamSet{paramAllowed: true}, []int{0, 1, 2}, nil, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := readSettings(testCase.raw)
			var allowed []int
			for code := range 4 {
				if got.allowed[code] {
					allowed = append(allowed, code)
				}
			}
			if !slices.Equal(allowed, testCase.wantAllowed) ||
				len(got.problems) != testCase.wantProblems {
				t.Fatalf("allowed = %v, problems = %q", allowed, got.problems)
			}
			for _, probe := range testCase.wantPaths {
				want := probe[0] != '!'
				if !want {
					probe = probe[1:]
				}
				if got.paths.Match(probe) != want {
					t.Fatalf("paths match %q = %v, want %v", probe, !want, want)
				}
			}
		})
	}
}

func TestDescribe_DerivesParamsFromSchema(t *testing.T) {
	t.Parallel()

	desc := Describe()
	want := []string{paramAllowed, paramPaths, pass.ParamTestSupport}
	if got := desc.ParamNames(); !slices.Equal(got, want) {
		t.Fatalf("params = %q", got)
	}
	if desc.Schema == nil || desc.Summary == "" || desc.Severity == "" {
		t.Fatalf("descriptor = %+v", desc)
	}
}

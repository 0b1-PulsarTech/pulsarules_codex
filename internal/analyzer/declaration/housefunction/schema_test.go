package housefunction

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestSchema_Decode(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		raw         pass.ParamSet
		wantLen     int
		wantProblem string
	}{
		{"unset", nil, 0, ""},
		{
			"home map with all fields",
			pass.ParamSet{paramHomes: []any{map[string]any{
				"home": "web/test/harness/wait.mjs", "message": "use the harness",
				"files": []any{"src/**"}, "allow": []any{"src/framework/**"},
			}}},
			1, "",
		},
		{"plain home glob", pass.ParamSet{paramHomes: "web/test/harness/*.mjs"}, 1, ""},
		{
			"unknown key",
			pass.ParamSet{paramHomes: []any{map[string]any{
				"home": "web/x.mjs", "path": "x",
			}}},
			0, `homes: entry 0: unknown key "path"`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got, problems := schema().Decode(testCase.raw)
			if len(got.homes) != testCase.wantLen {
				t.Fatalf("homes = %+v, want %d entries", got.homes, testCase.wantLen)
			}
			if testCase.wantProblem == "" {
				if len(problems) != 0 {
					t.Fatalf("problems = %q, want none", problems)
				}
				return
			}
			if len(problems) != 1 || !strings.Contains(problems[0], testCase.wantProblem) {
				t.Fatalf("problems = %q, want %q", problems, testCase.wantProblem)
			}
		})
	}
}

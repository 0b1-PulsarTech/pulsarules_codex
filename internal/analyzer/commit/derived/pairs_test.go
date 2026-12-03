package derived

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestReadPairs(t *testing.T) {
	t.Parallel()

	good := map[string]any{"source": "wj/protocol.go", "generated": []any{"out/*.ts", "t/*.golden"}}
	testCases := []struct {
		name         string
		params       pass.ParamSet
		wantPairs    int
		wantProblems string
	}{
		{name: "unset", params: pass.ParamSet{}},
		{name: "valid", params: pass.ParamSet{"d": []any{good}}, wantPairs: 1},
		{name: "not a list", params: pass.ParamSet{"d": "x"}, wantProblems: "must be a list"},
		{
			name:         "not a map",
			params:       pass.ParamSet{"d": []any{"x"}},
			wantProblems: "invalid d entry 0",
		},
		{
			name:         "missing generated",
			params:       pass.ParamSet{"d": []any{map[string]any{"source": "a.go"}}},
			wantProblems: "generated must list",
		},
		{
			name: "two sources",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": []any{"a", "b"}, "generated": "c"}},
			},
			wantProblems: "source must be one glob",
		},
		{
			name: "unknown key",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": "a", "generated": "c", "extra": 1}},
			},
			wantProblems: `unknown key "extra"`,
		},
		{
			name: "source matching every path",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": "**", "generated": "out/*.ts"}},
			},
			wantProblems: `source "**" matches every path`,
		},
		{
			name: "generated matching every path",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": "a.go", "generated": []any{"x/*.ts", "**/*"}}},
			},
			wantProblems: `generated "**/*" matches every path`,
		},
		{
			name: "generated star at the root",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": "a.go", "generated": "*"}},
			},
			wantProblems: `generated "*" matches every path`,
		},
		{
			name: "bad glob",
			params: pass.ParamSet{
				"d": []any{map[string]any{"source": "[", "generated": "c"}},
			},
			wantProblems: "invalid source pattern",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			pairs, problems := ReadPairs(testCase.params, "d")
			if len(pairs) != testCase.wantPairs {
				t.Fatalf("pairs = %d, want %d", len(pairs), testCase.wantPairs)
			}
			joined := strings.Join(problems, "|")
			if testCase.wantProblems == "" && joined != "" ||
				!strings.Contains(joined, testCase.wantProblems) {
				t.Fatalf("problems = %q, want %q", joined, testCase.wantProblems)
			}
		})
	}
}

func TestLinks(t *testing.T) {
	t.Parallel()

	pairs, _ := ReadPairs(pass.ParamSet{"d": []map[string]any{{
		"source": "wj/protocol.go", "generated": []string{"t/*.golden"},
	}}}, "d")
	got := Resolve([]string{"wj/protocol.go", "t/p.golden", "z.go"}, Links(pairs, []string{
		"wj/protocol.go", "t/p.golden", "z.go",
	}))
	if !got.Sources["wj/protocol.go"] || !got.Outputs["t/p.golden"] || len(got.Outputs) != 1 {
		t.Fatalf("Resolve() = %+v", got)
	}
}

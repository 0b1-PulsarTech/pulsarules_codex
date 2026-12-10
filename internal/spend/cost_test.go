package spend

import (
	"strings"
	"testing"
)

func TestPrice(t *testing.T) {
	t.Parallel()

	rates := Rates{
		"acme-model": {
			Input: 1, Output: 2, Cache: CacheRate{Read: 0.5, Write5m: 3, Write1h: 4},
		},
	}
	turn := Turn{
		Model: "acme-model-20260101",
		Tokens: Tokens{
			Input: 1_000_000, Output: 1_000_000, CacheRead: 2_000_000, CacheWrite: 2_000_000,
		},
		CacheWrite1h: 1_000_000,
	}
	testCases := []struct {
		name         string
		rates        Rates
		turn         Turn
		want         float64
		wantUnpriced int
	}{
		{"prefix match with both write tiers", rates, turn, 1 + 2 + 1 + 3 + 4, 0},
		{"unknown model", rates, Turn{Model: "other", Tokens: Tokens{Input: 5}}, 0, 1},
		{"no tokens is not unpriced", rates, Turn{Model: "<synthetic>"}, 0, 0},
		{
			"builtin opus",
			nil,
			Turn{Model: "claude-opus-5-5", Tokens: Tokens{Input: 1_000_000}},
			4,
			0,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			priced, unpriced := Price([]Turn{testCase.turn}, mustBuiltin(t).Merge(testCase.rates))
			if priced[0].Cost != testCase.want || unpriced != testCase.wantUnpriced {
				t.Fatalf("cost=%v unpriced=%d, want %v and %d",
					priced[0].Cost, unpriced, testCase.want, testCase.wantUnpriced)
			}
		})
	}
}

func TestGroup_SplitsCostLikeTokens(t *testing.T) {
	t.Parallel()

	turns := []Turn{{Agent: "fixer", Tools: []string{"Bash", "Read"}, Cost: 3}}
	got := Group(turns, ByTool, 1)
	if got.Cost != 3 || got.Rows[0].Cost != 1.5 || got.Rows[1].Cost != 1.5 {
		t.Fatalf("cost = %+v", got)
	}
}

func TestWriteText_ShowsBytesAndCost(t *testing.T) {
	t.Parallel()

	turns := []Turn{{
		Agent: "fixer", Tools: []string{"Read"}, Tokens: Tokens{Input: 10}, Cost: 2,
		Results: []ToolResult{{Tool: "Read", Bytes: 77}},
	}}
	result := Group(turns, ByTool, 1)
	result.Priced = true
	var out strings.Builder
	if err := WriteText(&out, result); err != nil {
		t.Fatalf("WriteText: %v", err)
	}
	for _, want := range []string{"res=77", "cost=$2.00 (100.0%)", "cost $2.00 (unpriced turns: 0"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("output lacks %q:\n%s", want, out.String())
		}
	}
}

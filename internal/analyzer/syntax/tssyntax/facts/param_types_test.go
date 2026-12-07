package facts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestCollect_ParamTypesAndConstructions(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []syntax.ParamType
	}{
		{
			"typed and untyped",
			"function run(id: string, signal?: AbortSignal, loose) {}\n",
			[]syntax.ParamType{
				{Name: "id", Type: "string"},
				{Name: "signal", Type: "AbortSignal", Optional: true},
				{Name: "loose"},
			},
		},
		{
			"a default value makes it optional",
			"function run(id: string, signal: AbortSignal | undefined = undefined) {}\n",
			[]syntax.ParamType{
				{Name: "id", Type: "string"},
				{Name: "signal", Type: "AbortSignal | undefined", Optional: true},
			},
		},
		{
			"this is not a position",
			"function run(this: Repo, signal: AbortSignal) {}\n",
			[]syntax.ParamType{{Name: "signal", Type: "AbortSignal"}},
		},
		{
			"destructured has no name",
			"function run({ a }: Opts) {}\n",
			[]syntax.ParamType{{Type: "Opts"}},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, testCase.text, Options{})
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			if got := file.Functions[0].ParamTypes; !slices.Equal(got, testCase.want) {
				t.Errorf("ParamTypes = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_Constructions(t *testing.T) {
	t.Parallel()

	file := collectOf(
		t,
		"const ctrl = new AbortController();\nrun(new Map());\nfoo();\n",
		Options{},
	)
	if len(file.Constructions) != 2 || file.Constructions[0].Name != "AbortController" ||
		file.Constructions[0].Assign != "ctrl" || file.Constructions[1].Name != "Map" {
		t.Fatalf("Constructions = %+v", file.Constructions)
	}
	if len(file.Calls) != 2 {
		t.Fatalf("Calls = %d, want 2 (new is not a call)", len(file.Calls))
	}
}

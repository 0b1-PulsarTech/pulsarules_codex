package facts

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func resultTypes(results []syntax.Result) []string {
	types := make([]string, 0, len(results))
	for _, result := range results {
		types = append(types, result.Type)
	}
	return types
}

func TestCollect_FunctionResults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{
			"tuple return",
			"function f(): [A, B, C, D] { return x; }\n",
			[]string{"A", "B", "C", "D"},
		},
		{
			"promise of a tuple", "async function f(): Promise<[A, B]> { return x; }\n",
			[]string{"A", "B"},
		},
		{
			"readonly tuple", "function f(): readonly [A, B, C, D] { return x; }\n",
			[]string{"A", "B", "C", "D"},
		},
		{"readonly array is not a tuple", "function f(): readonly A[] { return x; }\n", nil},
		{"arrow with a tuple", "const f = (): [A, B] => x;\n", []string{"A", "B"}},
		{
			"method with a tuple",
			"class K { m(): [A, B, C] { return x; } }\n",
			[]string{"A", "B", "C"},
		},
		{"object type is the fix", "function f(): { a: A; b: B } { return x; }\n", nil},
		{"plain type", "function f(): string { return x; }\n", nil},
		{"no annotation", "function f() { return x; }\n", nil},
		{"array is not a tuple", "function f(): A[] { return x; }\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, testCase.text, Options{})
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			if got := resultTypes(file.Functions[0].Results); !slices.Equal(got, testCase.want) {
				t.Errorf("results = %v, want %v", got, testCase.want)
			}
		})
	}
}

func TestCollect_LabeledTupleKeepsNames(t *testing.T) {
	t.Parallel()

	file := collectOf(t, "function f(): [a: A, b: B] { return x; }\n", Options{})
	want := []syntax.Result{{Name: "a", Type: "A"}, {Name: "b", Type: "B"}}
	if got := file.Functions[0].Results; !slices.Equal(got, want) {
		t.Errorf("results = %v, want %v", got, want)
	}
}

func TestCollect_BodilessSignatures(t *testing.T) {
	t.Parallel()

	text := "interface Api {\n  load(): [A, B, C, D];\n}\n" +
		"type Maker = () => [A, B];\n" +
		"declare function make(): [A, B, C];\n" +
		"function over(): [A, B];\nfunction over(): [A, B] { return x; }\n"
	file := collectOf(t, text, Options{})
	got := map[string]int{}
	for _, signature := range file.Signatures {
		got[signature.Name] = len(signature.Results)
	}
	want := map[string]int{"load": 4, "Maker": 2, "make": 3, "over": 2}
	if len(got) != len(want) {
		t.Fatalf("signatures = %v, want %v", got, want)
	}
	for name, count := range want {
		if got[name] != count {
			t.Errorf("signature %s results = %d, want %d", name, got[name], count)
		}
	}
	if file.Signatures[0].Line != 2 {
		t.Errorf("first signature line = %d, want 2", file.Signatures[0].Line)
	}
}

func TestCollect_BodilessParamTypes(t *testing.T) {
	t.Parallel()

	file := collectOf(
		t, "interface Api {\n  load(id: string, signal?: AbortSignal): void;\n}\n", Options{},
	)
	want := []syntax.ParamType{
		{Name: "id", Type: "string"},
		{Name: "signal", Type: "AbortSignal", Optional: true},
	}
	if len(file.Signatures) != 1 || !slices.Equal(file.Signatures[0].ParamTypes, want) {
		t.Fatalf("signatures = %+v, want param types %v", file.Signatures, want)
	}
}

func TestCollect_TestCallbacks(t *testing.T) {
	t.Parallel()

	text := "describe('a', () => {\n  it('b', () => {\n    run();\n  });\n" +
		"  beforeEach(() => { setup(); });\n  const helper = () => 1;\n});\n"
	testCases := []struct {
		name   string
		inTest bool
		want   []bool
	}{
		{"in a test file", true, []bool{true, true, true, false}},
		{"in a source file", false, []bool{false, false, false, false}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, text, Options{IsTest: testCase.inTest})
			var got []bool
			for _, fn := range file.Functions {
				got = append(got, fn.Test)
			}
			if !slices.Equal(got, testCase.want) {
				t.Errorf("test flags = %v, want %v", got, testCase.want)
			}
		})
	}
}

package facts

import (
	"slices"
	"testing"
)

func TestCollect_ParamDefaults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want []string
	}{
		{"identifier default", "function run(a = limit) {}\n", []string{"limit"}},
		{
			"call with arguments",
			"function run(a = clamp(other, 3), b) {}\n",
			[]string{"clamp", "other"},
		},
		{"arrow default", "const run = (a = limit) => a;\n", []string{"limit"}},
		{"method default", "class A {\n  m(a = limit) {}\n}\n", []string{"limit"}},
		{"parameter name is not a reference", "function run(limit) {}\n", nil},
		{"no parameters", "function run() {}\n", nil},
		{"default holding a string", "function run(a = 'limit (x)') {}\n", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collectOf(t, testCase.text, Options{})
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			if got := file.Functions[0].ParamDefaults; !slices.Equal(got, testCase.want) {
				t.Errorf("ParamDefaults = %v, want %v", got, testCase.want)
			}
		})
	}
}

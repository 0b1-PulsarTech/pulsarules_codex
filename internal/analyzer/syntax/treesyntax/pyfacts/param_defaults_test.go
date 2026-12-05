package pyfacts

import (
	"slices"
	"testing"
)

func TestCollect_ParamDefaults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		def  string
		want []string
	}{
		{"identifier default", "def f(a=LIMIT):", []string{"LIMIT"}},
		{"call with arguments", "def f(a=min(OTHER, 3), b=1):", []string{"min", "OTHER"}},
		{"typed default", "def f(a: int = LIMIT, *, b=None):", []string{"LIMIT"}},
		{"parameter name is not a reference", "def f(limit):", nil},
		{"no parameters", "def f():", nil},
		{"default holding a string", `def f(a="limit (x)"):`, nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			file := collect(t, testCase.def, "    return 1")
			if len(file.Functions) != 1 {
				t.Fatalf("functions = %d, want 1", len(file.Functions))
			}
			if got := file.Functions[0].ParamDefaults; !slices.Equal(got, testCase.want) {
				t.Errorf("ParamDefaults = %v, want %v", got, testCase.want)
			}
		})
	}
}

package signatures

import "testing"

func TestCollect_ParamDefaults(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		source string
	}{
		{"parameters without defaults", "package p\n\nfunc f(limit int, rest ...int) {}\n"},
		{"no parameters", "package p\n\nfunc f() {}\n"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			funcs, _ := collect(t, testCase.source)
			if len(funcs) != 1 || funcs[0].ParamDefaults != nil {
				t.Fatalf("funcs = %+v, want no param defaults", funcs)
			}
		})
	}
}

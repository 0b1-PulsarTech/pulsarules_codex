package facts

import "testing"

func TestFunctionOverride(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want bool
	}{
		{"override modifier", "class A extends B { override m() {} }\n", true},
		{"public override", "class A extends B { public override m() {} }\n", true},
		{"plain method", "class A { m() {} }\n", false},
		{"function", "function m() {}\n", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			fns := functionsOf(t, testCase.text, Options{}).out
			if len(fns) != 1 || fns[0].Override != testCase.want {
				t.Fatalf("functions %+v, want one with Override %v", fns, testCase.want)
			}
		})
	}
}

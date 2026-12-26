package syntax

import "testing"

func TestFile_Enclosing(t *testing.T) {
	t.Parallel()

	file := &File{Functions: []Function{
		{Name: "Run", Class: "First", Line: 2, BodyEnd: 10},
		{Name: "inner", Line: 4, BodyEnd: 6},
		{Name: "Run", Class: "Second", Line: 12, BodyEnd: 12},
	}}
	testCases := []struct {
		name string
		line int
		want string
	}{
		{"before every function", 1, ""},
		{"a method carries its class", 2, "First.Run"},
		{"the innermost one", 5, "inner"},
		{"after the inner one", 7, "First.Run"},
		{"a one-line method", 12, "Second.Run"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := file.Enclosing(testCase.line); got != testCase.want {
				t.Errorf("Enclosing(%d) = %q, want %q", testCase.line, got, testCase.want)
			}
		})
	}
}

package textalias

import "testing"

func TestStack_Shadowing(t *testing.T) {
	t.Parallel()

	scope := aliasScopes()
	scope.Assign("local", textValue("x"), Span{1, 5})
	scope.Assign("later", textValue("x"), Span{20, 25})
	scope.Hide("param", Span{})
	inner := aliasScopes()
	inner.Hide("param", Span{})
	stack := Stack[testValue]{scope, inner}
	testCases := []struct {
		name string
		got  bool
		want bool
	}{
		{"bound before test", stack.Bound("local", 10), true},
		{"assignment after test is not bound", stack.Bound("later", 10), false},
		{"hidden parameter is bound", stack.Bound("param", 10), true},
		{"hidden at", stack.Hidden("param", 10), true},
		{"hidden from inner scope", stack.HiddenFrom("param", 10, 1), true},
		{"hidden from outside inner scope", stack.HiddenFrom("param", 10, 2), false},
		{"unknown name", stack.Bound("absent", 10), false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if testCase.got != testCase.want {
				t.Fatalf("got %v, want %v", testCase.got, testCase.want)
			}
		})
	}
}

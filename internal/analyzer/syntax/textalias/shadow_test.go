package textalias

import "testing"

func TestStack_Bound(t *testing.T) {
	t.Parallel()

	scope := aliasScopes()
	scope.Assign("local", textValue("x"), 5)
	scope.Assign("later", textValue("x"), 25)
	scope.Hide("param", 0)
	inner := aliasScopes()
	inner.Hide("param", 0)
	stack := Stack[testValue]{scope, inner}
	testCases := []struct {
		name string
		got  bool
		want bool
	}{
		{"bound before test", stack.Bound("local", 10), true},
		{"assignment after test is not bound", stack.Bound("later", 10), false},
		{"hidden parameter is bound", stack.Bound("param", 10), true},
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

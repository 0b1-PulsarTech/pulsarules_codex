package printable

import "testing"

func TestJoinAnd(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		items []string
		want  string
	}{
		{"empty", nil, ""},
		{"single", []string{"a"}, "a"},
		{"pair", []string{"a", "b"}, "a and b"},
		{"three", []string{"a", "b", "c"}, "a, b and c"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := JoinAnd(testCase.items); got != testCase.want {
				t.Fatalf("JoinAnd(%q) = %q, want %q", testCase.items, got, testCase.want)
			}
		})
	}
}

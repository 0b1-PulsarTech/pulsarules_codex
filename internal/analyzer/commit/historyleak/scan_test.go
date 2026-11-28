package historyleak

import "testing"

func TestIsStringList(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		raw  any
		want bool
	}{
		{"nil", nil, true},
		{"typed list", []string{"acme"}, true},
		{"typed list with a blank", []string{"acme", " "}, false},
		{"empty typed list", []string{}, true},
		{"any list", []any{"acme"}, true},
		{"any list with a number", []any{1}, false},
		{"scalar", "acme", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := isStringList(testCase.raw); got != testCase.want {
				t.Errorf("isStringList(%v) = %v, want %v", testCase.raw, got, testCase.want)
			}
		})
	}
}

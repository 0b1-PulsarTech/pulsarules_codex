package ascii

import "testing"

func TestIsSpace(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		char byte
		want bool
	}{
		{"space", ' ', true},
		{"tab", '\t', true},
		{"carriage return", '\r', true},
		{"line feed", '\n', true},
		{"form feed", '\f', false},
		{"vertical tab", '\v', false},
		{"zero", 0, false},
		{"letter", 'a', false},
		{"non ascii", 0xA0, false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := IsSpace(testCase.char); got != testCase.want {
				t.Fatalf("IsSpace(%q) = %v, want %v", testCase.char, got, testCase.want)
			}
		})
	}
}

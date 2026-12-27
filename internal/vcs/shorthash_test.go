package vcs

import "testing"

func TestShortHash(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		hash string
		want string
	}{
		{"full hash", "0123456789abcdef0123456789abcdef01234567", "0123456"},
		{"exact length", "0123456", "0123456"},
		{"shorter hash", "abc", "abc"},
		{"empty hash", "", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := ShortHash(testCase.hash); got != testCase.want {
				t.Fatalf("ShortHash(%q) = %q, want %q", testCase.hash, got, testCase.want)
			}
		})
	}
}

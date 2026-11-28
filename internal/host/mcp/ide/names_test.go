package ide

import "testing"

func TestShellQuote(t *testing.T) {
	t.Parallel()

	testCases := []struct{ name, in, want string }{
		{"plain", "goland", `'goland'`},
		{"embedded quote", "it's", `'it'"'"'s'`},
		{"dash", "--help", `'--help'`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := shellQuote(testCase.in); got != testCase.want {
				t.Errorf("shellQuote(%q) = %s, want %s", testCase.in, got, testCase.want)
			}
		})
	}
}

func TestSafeName(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		in   string
		want bool
	}{
		{"plain", "goland-2_x.y", true},
		{"option like", "--help", true},
		{"space", "My GoLand", false},
		{"newline", "a\nb", false},
		{"escape", "a\x1b", false},
		{"quote", "it's", false},
		{"empty", "", false},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := SafeName(testCase.in); got != testCase.want {
				t.Errorf("SafeName(%q) = %v, want %v", testCase.in, got, testCase.want)
			}
		})
	}
}

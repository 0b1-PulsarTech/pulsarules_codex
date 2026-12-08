package correction

import (
	"strings"
	"testing"
)

func TestExcerpt(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		text string
		want string
	}{
		{"email", "write to ada@example.test now", "write to <email> now"},
		{"home path", "never edit /work/acme/user/x.go", "never edit ~/x.go"},
		{"home itself", "cd /work/acme/user please", "cd ~ please"},
		{"other path kept", "never edit /opt/acme/x.go", "never edit /opt/acme/x.go"},
		{"api token", "use sk-abc123def456ghi789jkl012 here", "use <token> here"},
		{"mixed long token", "key Ab3dEf6hIj9kLm2nOp5qRs8t ok", "key <token> ok"},
		{"plain long word kept", "internationalization-related", "internationalization-related"},
		{"whitespace collapsed", "a\n\n  b", "a b"},
		{"truncated", strings.Repeat("abcd ", 40), strings.Repeat("abcd ", 23) + "ab..."},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			if got := Excerpt(testCase.text, "/work/acme/user"); got != testCase.want {
				t.Fatalf("Excerpt() = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestExcerpt_NeverLongerThanTheLimit(t *testing.T) {
	t.Parallel()

	if got := []rune(Excerpt(strings.Repeat("e", 500), "")); len(got) != 120 {
		t.Fatalf("len = %d, want 120", len(got))
	}
}

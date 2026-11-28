package subagent

import (
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

func decodeValue(t *testing.T, literal string) string {
	t.Helper()

	var doc struct {
		Value string `toml:"value"`
	}
	if _, err := toml.Decode("value = "+literal+"\n", &doc); err != nil {
		t.Fatalf("not valid TOML: %v\n%s", err, literal)
	}
	return doc.Value
}

func TestTomlBasic(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		input string
	}{
		{"plain", "Reviews a change."},
		{"colon", "Reviews: correctness"},
		{"double quote", `Says "hi"`},
		{"backslash", `C:\path\n`},
		{"single quotes", "it's '''x'''"},
		{"tab", "a\tb"},
		{"newline", "a\nb"},
		{"carriage return", "a\r\nb"},
		{"escape and delete", "a\x1bb\x7fc"},
		{"nul", "a\x00b"},
		{"unicode", "caf\u00e9 \u2014 done"},
		{"empty", ""},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			literal := tomlBasic(testCase.input)
			if strings.Contains(literal, "\n") {
				t.Errorf("single-line string holds a raw newline: %q", literal)
			}
			if got := decodeValue(t, literal); got != testCase.input {
				t.Errorf("round trip = %q, want %q", got, testCase.input)
			}
		})
	}
}

func TestTomlMultiline(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		input       string
		wantLiteral bool
	}{
		{"plain", "line one\nline two\n", true},
		{"backslashes stay raw", "a \\ b \\n c\n", true},
		{"double quotes stay raw", `say "hi" and """ too` + "\n", true},
		{"single quote at the end", "it's '\n", true},
		{"two single quotes at the end", "x ''\n", true},
		{"tab", "a\tb\n", true},
		{"triple single quote", "has ''' inside\n", false},
		{"both triple quotes", "a ''' b \"\"\" c\n", false},
		{"triple quote then backslash", "''' \\ \"\"\"\n", false},
		{"escape character", "a\x1bb\n", false},
		{"carriage return", "a\r\nb\n", false},
		{"delete character", "a\x7fb\n", false},
		{"leading newline", "\nstarts empty\n", true},
		{"unicode", "caf\u00e9 \u2014\n", true},
		{"empty", "", true},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			literal := tomlMultiline(testCase.input)
			isLiteral := strings.HasPrefix(literal, "'''")
			if isLiteral != testCase.wantLiteral {
				t.Errorf(
					"literal form = %v, want %v:\n%s",
					isLiteral,
					testCase.wantLiteral,
					literal,
				)
			}
			if got := decodeValue(t, literal); got != testCase.input {
				t.Errorf("round trip = %q, want %q", got, testCase.input)
			}
		})
	}
}

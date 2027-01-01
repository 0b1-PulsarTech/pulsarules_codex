package mixedreceiver

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func TestExceptions_Matches(t *testing.T) {
	t.Parallel()

	setString := syntax.Function{
		Name:       "Set",
		ParamTypes: []syntax.ParamType{{Name: "value", Type: "string"}},
		Results:    []syntax.Result{{Type: "error"}},
	}
	testCases := []struct {
		name  string
		entry string
		fn    syntax.Function
		want  bool
	}{
		{name: "a plain name", entry: "Set", fn: setString, want: true},
		{name: "another name", entry: "Get", fn: setString},
		{
			name:  "a prefix star",
			entry: "Marshal*",
			fn:    syntax.Function{Name: "MarshalJSON"},
			want:  true,
		},
		{
			name:  "a suffix star",
			entry: "*Value",
			fn:    syntax.Function{Name: "DateValue"},
			want:  true,
		},
		{
			name:  "a star on both ends",
			entry: "*Text*",
			fn:    syntax.Function{Name: "AppendTextTo"},
			want:  true,
		},
		{name: "a suffix star on a prefix", entry: "*Value", fn: syntax.Function{Name: "ValueOf"}},
		{name: "the same signature", entry: "Set(string) error", fn: setString, want: true},
		{name: "another parameter type", entry: "Set(int) error", fn: setString},
		{name: "a missing result", entry: "Set(string)", fn: setString},
		{
			name:  "two results",
			entry: "Pair() (int, error)",
			fn: syntax.Function{
				Name:    "Pair",
				Results: []syntax.Result{{Type: "int"}, {Type: "error"}},
			},
			want: true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := slices.ContainsFunc(
				parseExceptions([]string{testCase.entry}),
				func(rule exception) bool { return rule.matches(testCase.fn) },
			)
			if got != testCase.want {
				t.Fatalf(
					"%q matches %+v: got %t, want %t",
					testCase.entry, testCase.fn, got, testCase.want,
				)
			}
		})
	}
}

func TestExceptions_Invalid(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry string
		want  []string
	}{
		{name: "a name", entry: "Scan"},
		{
			name:  "a star in the middle",
			entry: "Re*port",
			want:  []string{`invalid except entry "Re*port"`},
		},
		{name: "a bare star", entry: "*", want: []string{`invalid except entry "*"`}},
		{name: "an empty entry", entry: "", want: []string{`invalid except entry ""`}},
		{
			name:  "an unreadable signature",
			entry: "Set(",
			want:  []string{`invalid except entry "Set("`},
		},
		{
			name:  "a named parameter",
			entry: "Set(value string)",
			want:  []string{`invalid except entry "Set(value string)"`},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got := invalidExceptions([]string{testCase.entry})
			if !slices.Equal(got, testCase.want) {
				t.Fatalf("got %q, want %q", got, testCase.want)
			}
		})
	}
}

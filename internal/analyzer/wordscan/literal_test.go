package wordscan

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestMeasureLiterals(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		lang      language.ID
		text      string
		wantNames []string
		wantSize  int
	}{
		{
			"go raw ending in backslash",
			language.Go, "`raw\\` + b",
			[]string{"b"},
			2,
		},
		{"go double quote rune", language.Go, `'"' + b`, []string{"b"}, 2},
		{"go escaped rune", language.Go, `'\'' + b`, []string{"b"}, 2},
		{"dart raw", language.Dart, `r'\' + b`, []string{"b"}, 2},
		{"dart triple quote", language.Dart, `'''it's x''' + b`, []string{"b"}, 2},
		{"python triple quote", language.Python, `'''it's x''' + b`, []string{"b"}, 2},
		{
			"python triple double with quote",
			language.Python, `"""say "hi" now""" + b`,
			[]string{"b"},
			2,
		},
		{"python triple doc", language.Python, `"""doc"""`, nil, 1},
		{"dart triple doc", language.Dart, `"""doc"""`, nil, 1},
		{"python raw bytes", language.Python, `rb'\\' + b`, []string{"b"}, 2},
		{"python f string", language.Python, `f"x" + b`, []string{"b"}, 2},
		{"python unicode", language.Python, `u'x' + b`, []string{"b"}, 2},
		{"python raw protects quote", language.Python, `r'\'' + b`, []string{"b"}, 2},
		{
			"ts nested template",
			language.TypeScript, "`${b + `y ${c}`}` + e",
			[]string{"b", "c", "e"},
			2,
		},
		{
			"js nested template",
			language.JavaScript, "`${b + `y ${c}`}` + e",
			[]string{"b", "c", "e"},
			2,
		},
		{
			"svelte nested template",
			language.Svelte, "`${b + `y ${c}`}` + e",
			[]string{"b", "c", "e"},
			2,
		},
		{
			"ts single quoted interpolation",
			language.TypeScript, `'${b}' + e`,
			[]string{"e"},
			2,
		},
		{
			"js single quoted interpolation",
			language.JavaScript, `'${b}' + e`,
			[]string{"e"},
			2,
		},
		{
			"svelte single quoted interpolation",
			language.Svelte, `'${b}' + e`,
			[]string{"e"},
			2,
		},
		{
			"dart interpolation",
			language.Dart, `'$prefix-${other.name}' + b`,
			[]string{"prefix", "other", "b"},
			2,
		},
		{"dart raw interpolation", language.Dart, `r'$prefix' + b`, []string{"b"}, 2},
		{
			"python f escaped braces",
			language.Python, `f"{prefix}-{{x}}" + b`,
			[]string{"prefix", "b"},
			2,
		},
		{"python plain braces", language.Python, `"{prefix}" + b`, []string{"b"}, 2},
		{"go unclosed quote", language.Go, "\"open\nb", []string{"b"}, 2},
		{"dart unclosed quote", language.Dart, "\"open\nb", []string{"b"}, 2},
		{"python unclosed quote", language.Python, "\"open\nb", []string{"b"}, 2},
		{"ts unclosed quote", language.TypeScript, "\"open\nb", []string{"b"}, 2},
		{"svelte unclosed quote", language.Svelte, "\"open\nb", []string{"b"}, 2},
		{"go unclosed backquote", language.Go, "`open b", nil, 1},
		{"ts unclosed backquote", language.TypeScript, "`open b", nil, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, size := Measure(testCase.lang, testCase.text)
			if !slices.Equal(names, testCase.wantNames) || size != testCase.wantSize {
				t.Fatalf(
					"Measure(%q, %q) = %q, %d, want %q, %d",
					testCase.lang, testCase.text, names, size,
					testCase.wantNames, testCase.wantSize,
				)
			}
		})
	}
}

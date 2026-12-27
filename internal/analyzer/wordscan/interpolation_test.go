package wordscan

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestDartInterpolation(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		text      string
		wantNames []string
		wantSize  int
	}{
		{"split interpolation", `'$a$b' + c`, []string{"a", "b", "c"}, 2},
		{"repeated underscore", `'$_x$_x'`, []string{"_x", "_x"}, 1},
		{"mixed interpolation", `'$a${b}$c'`, []string{"a", "b", "c"}, 1},
		{"empty interpolation", `'$$'`, nil, 1},
		{"dollar outside interpolation", `a$b + c`, []string{"a$b", "c"}, 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, size := Measure(language.Dart, testCase.text)
			if !slices.Equal(names, testCase.wantNames) || size != testCase.wantSize {
				t.Fatalf(
					"Measure(%q, %q) = %q, %d, want %q, %d",
					language.Dart, testCase.text, names, size,
					testCase.wantNames, testCase.wantSize,
				)
			}
		})
	}
}

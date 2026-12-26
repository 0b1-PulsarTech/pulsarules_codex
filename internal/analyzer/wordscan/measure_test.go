package wordscan

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestMeasureNumbers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		text     string
		wantSize int
	}{
		{"hex", "0xFF", 1},
		{"binary", "0b1010", 1},
		{"exponent", "1e9", 1},
		{"fraction exponent", "1.5e-3", 1},
		{"hex exponent", "0x1p-2", 1},
		{"suffix n", "10n", 1},
		{"imaginary", "1i", 1},
		{"underscore", "1_000", 1},
		{"hex plus without p", "0xE+1", 2},
		{"range dots", "1..5", 2},
		{"member call", "2.toString()", 2},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, size := Measure(language.Go, testCase.text)
			if len(names) != 0 || size != testCase.wantSize {
				t.Fatalf(
					"Measure(%q) = %q, %d, want no names, %d",
					testCase.text, names, size,
					testCase.wantSize,
				)
			}
		})
	}
}

func TestMeasureMembers(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		text      string
		wantNames []string
		wantSize  int
	}{
		{"member same line", "a.b + c", []string{"a", "c"}, 3},
		{"member next line", "a.\nb", []string{"a"}, 2},
		{"spread rest", "...rest", []string{"rest"}, 1},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			names, size := Measure(language.Go, testCase.text)
			if !slices.Equal(names, testCase.wantNames) || size != testCase.wantSize {
				t.Fatalf(
					"Measure(%q) = %q, %d, want %q, %d",
					testCase.text, names, size,
					testCase.wantNames, testCase.wantSize,
				)
			}
		})
	}
}

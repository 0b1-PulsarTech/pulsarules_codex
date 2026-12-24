package nolint

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestSuppressedRules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		lang          language.ID
		body          string
		wantDirective string
		want          []string
	}{
		{"dart list", language.Dart, "ignore: a, b", "ignore", []string{"a", "b"}},
		{"dart file wide", language.Dart, "ignore_for_file: a", "ignore", []string{"a"}},
		{"noqa after prose", language.Python, "x # noqa: E501 # why", "noqa", []string{"E501"}},
		{"bare noqa", language.Python, "noqa", "", nil},
		{"other language", language.TypeScript, "eslint-disable a", "", nil},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			directive, got := suppressedRules(testCase.lang, testCase.body)
			if directive != testCase.wantDirective || !slices.Equal(got, testCase.want) {
				t.Errorf(
					"got %q %v, want %q %v",
					directive,
					got,
					testCase.wantDirective,
					testCase.want,
				)
			}
		})
	}
}

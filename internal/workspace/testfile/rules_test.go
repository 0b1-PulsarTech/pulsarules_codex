package testfile

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestLanguageRulesCoverEveryLanguage(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		rule rule
	}{
		{"go", languageRules()[language.Go]},
		{"dart", languageRules()[language.Dart]},
		{"typescript", languageRules()[language.TypeScript]},
		{"javascript", languageRules()[language.JavaScript]},
		{"python", languageRules()[language.Python]},
		{"svelte", languageRules()[language.Svelte]},
		{"fallback", fallbackRule()},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			count := len(testCase.rule.markers) + len(testCase.rule.suffixes) +
				len(testCase.rule.prefixes)
			if count == 0 {
				t.Errorf("rule %q has no markers, prefixes or suffixes", testCase.name)
			}
		})
	}
}

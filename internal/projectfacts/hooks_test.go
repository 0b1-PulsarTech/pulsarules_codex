package projectfacts

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestResolver_Hooks(t *testing.T) {
	t.Parallel()

	configured := &projectfile.File{Hooks: hookcfg.Entry{PreSearch: hookcfg.PreSearch{
		Languages: map[language.ID]hookcfg.LanguageChoice{language.Dart: {Mode: hookcfg.ModeDeny}},
	}}}
	testCases := []struct {
		name   string
		config *projectfile.File
		lang   language.ID
		want   hookcfg.Mode
	}{
		{"no config keeps the go default", nil, language.Go, hookcfg.ModeDeny},
		{"no config keeps the dart default", nil, language.Dart, hookcfg.ModeNudge},
		{"a config choice wins", configured, language.Dart, hookcfg.ModeDeny},
		{"an untouched language keeps its default", configured, language.Go, hookcfg.ModeDeny},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			res := New(Inputs{Root: t.TempDir(), Config: testCase.config})
			if got := res.Hooks().PreSearch.ModeFor(testCase.lang); got != testCase.want {
				t.Errorf("ModeFor(%q) = %q, want %q", testCase.lang, got, testCase.want)
			}
		})
	}
}

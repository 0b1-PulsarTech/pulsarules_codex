package pass

import (
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestContext_Applies(t *testing.T) {
	t.Parallel()

	only := func(ids ...language.ID) func(language.ID) bool {
		return func(id language.ID) bool { return slices.Contains(ids, id) }
	}
	testCases := []struct {
		name  string
		probe func(language.ID) bool
		langs []language.ID
		want  bool
	}{
		{
			name:  "no probe means unknown, so it applies",
			langs: []language.ID{language.Go},
			want:  true,
		},
		{name: "no language declared applies", probe: only(), want: true},
		{
			name:  "project lacks the language",
			probe: only(language.Dart),
			langs: []language.ID{language.Go},
		},
		{
			name:  "project has the language",
			probe: only(language.Go),
			langs: []language.ID{language.Go},
			want:  true,
		},
		{
			name:  "any of several is enough",
			probe: only(language.Svelte),
			langs: []language.ID{language.TypeScript, language.JavaScript, language.Svelte},
			want:  true,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			ctx := &Context{HasLanguage: testCase.probe}
			if got := ctx.Applies(testCase.langs...); got != testCase.want {
				t.Errorf("Applies(%v) = %v, want %v", testCase.langs, got, testCase.want)
			}
		})
	}
}

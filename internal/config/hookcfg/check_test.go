package hookcfg

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/projectfile/strictyaml"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestEntryCheck(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry Entry
		want  string
	}{
		{name: "unset"},
		{
			name: "valid",
			entry: Entry{PreSearch: PreSearch{
				Mode: ModeNudge, Frequency: FrequencyOncePerTurn,
				Languages: map[language.ID]LanguageChoice{language.Dart: {Mode: ModeOff}},
			}},
		},
		{
			name:  "bad mode",
			entry: Entry{PreSearch: PreSearch{Mode: "wild"}},
			want:  `hooks.pre-search.mode: unknown mode "wild" (want deny|nudge|off)`,
		},
		{
			name:  "bad frequency",
			entry: Entry{PreSearch: PreSearch{Frequency: "hourly"}},
			want: `hooks.pre-search.frequency: unknown frequency "hourly" ` +
				`(want every-call|once-per-session|once-per-agent|once-per-turn)`,
		},
		{
			name: "bad language mode",
			entry: Entry{PreSearch: PreSearch{
				Languages: map[language.ID]LanguageChoice{language.Go: {Mode: "wild"}},
			}},
			want: `hooks.pre-search.languages.go.mode: unknown mode "wild"`,
		},
		{
			name: "language without a row",
			entry: Entry{PreSearch: PreSearch{
				Languages: map[language.ID]LanguageChoice{language.Svelte: {Mode: ModeDeny}},
			}},
			want: `hooks.pre-search.languages.svelte: "svelte" has no pre-search steering ` +
				`(want dart|go|javascript|python|rust|typescript)`,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			problems := strictyaml.NewProblems("x.yaml")
			testCase.entry.Check(strictyaml.Root(), problems)
			err := problems.Err()
			if testCase.want == "" {
				if err != nil {
					t.Fatalf("Check() = %v, want no problem", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), testCase.want) {
				t.Fatalf("Check() = %v, want containing %q", err, testCase.want)
			}
		})
	}
}

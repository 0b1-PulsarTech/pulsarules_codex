package hookcfg

import (
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func TestPreSearchModeFor(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		entry PreSearch
		lang  language.ID
		want  Mode
	}{
		{name: "go defaults to deny", lang: "go", want: ModeDeny},
		{name: "dart defaults to nudge", lang: "dart", want: ModeNudge},
		{name: "svelte defaults to deny", lang: "svelte", want: ModeDeny},
		{name: "other language defaults to off", lang: "vue", want: ModeOff},
		{
			name:  "a language without a row stays off whatever the shared mode",
			entry: PreSearch{Mode: ModeDeny},
			lang:  "vue",
			want:  ModeOff,
		},
		{
			name:  "global mode beats the default",
			entry: PreSearch{Mode: ModeOff},
			lang:  "go",
			want:  ModeOff,
		},
		{
			name: "language mode beats the global mode",
			entry: PreSearch{
				Mode: ModeOff, Languages: map[language.ID]LanguageChoice{"dart": {Mode: ModeDeny}},
			},
			lang: "dart", want: ModeDeny,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			if got := testCase.entry.ModeFor(testCase.lang); got != testCase.want {
				t.Fatalf("ModeFor(%q) = %q, want %q", testCase.lang, got, testCase.want)
			}
		})
	}
}

func TestPreSearchDefaults(t *testing.T) {
	t.Parallel()

	var entry PreSearch
	if got := entry.FrequencyOrDefault(); got != FrequencyOncePerAgent {
		t.Fatalf("FrequencyOrDefault() = %q, want %q", got, FrequencyOncePerAgent)
	}
	if !entry.SteersSubagents() {
		t.Fatal("SteersSubagents() = false, want true")
	}
	entry.Subagents = new(false)
	if entry.SteersSubagents() {
		t.Fatal("SteersSubagents() = true, want false")
	}
}

package langprune

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestSelection_Deselected(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	testCases := []struct {
		name      string
		languages detect.Set
		ids       []string
		id        string
		want      bool
	}{
		{
			name:      "other language",
			languages: detect.NewSet(language.Go),
			id:        "dart-style",
			want:      true,
		},
		{name: "same language", languages: detect.NewSet(language.Go), id: "go-style"},
		{
			name:      "named by the caller",
			languages: detect.NewSet(language.Go),
			ids:       []string{"dart-style"},
			id:        "dart-style",
		},
		{name: "no language prunes a language skill", id: "dart-style", want: true},
		{name: "no language keeps a neutral skill", id: "commits"},
		{name: "not a skill", languages: detect.NewSet(language.Go), id: "pulsarules-contract"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			sel := Selection{Index: idx, Languages: testCase.languages, IDs: testCase.ids}
			if got := sel.Deselected(testCase.id); got != testCase.want {
				t.Errorf("Deselected(%q) = %v, want %v", testCase.id, got, testCase.want)
			}
		})
	}
}

func TestSelection_KeptHint(t *testing.T) {
	t.Parallel()

	sel := Selection{Languages: detect.NewSet(language.Go)}
	if got := sel.KeptHint(nil); got != "" {
		t.Errorf("empty list hint = %q, want empty", got)
	}
	got := sel.KeptHint([]string{"dart-style"})
	for _, part := range []string{"go", "dart-style", "--languages", "language_depth"} {
		if !strings.Contains(got, part) {
			t.Errorf("hint %q lacks %q", got, part)
		}
	}
}

func TestSelection_Deselected_NoLanguage(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	sel := Selection{Index: idx}
	if !sel.Deselected("go-style") {
		t.Error("Deselected(go-style) = false, want a language skill pruned with no language")
	}
	if sel.Deselected("commits") {
		t.Error("Deselected(commits) = true, want a neutral skill kept")
	}
	sel.IDs = []string{"go-style"}
	if sel.Deselected("go-style") {
		t.Error("Deselected(go-style) = true, want a skill named by the caller kept")
	}
}

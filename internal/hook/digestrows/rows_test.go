package digestrows

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/config/hookcfg"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type projectFacts struct{ languages []language.ID }

func (facts projectFacts) HasLanguage(id language.ID) bool {
	return slices.Contains(facts.languages, id)
}

func (projectFacts) MCPName(string) (string, bool) { return "", false }

func (projectFacts) HasMCP(string) bool { return false }

func (projectFacts) SkillInstalled(string) bool { return true }

func (projectFacts) Hooks() hookcfg.Entry { return hookcfg.Entry{} }

type payload struct{}

func (payload) Agent() string { return "" }

func TestRows_Text(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load knowledge: %v", err)
	}
	polyglot := projectFacts{languages: []language.ID{
		language.Go, language.Dart, language.TypeScript, language.Python,
	}}
	testCases := []struct {
		name     string
		spec     Spec[payload]
		want     []string
		wantMiss []string
	}{
		{
			name: "go project", spec: Spec[payload]{
				Index: idx, Facts: projectFacts{languages: []language.ID{language.Go}},
				Languages: []language.ID{language.Go, language.Dart},
			},
			want:     []string{"Rules digest for go code", "integration-tests:"},
			wantMiss: []string{"Rules digest for dart"},
		},
		{
			name: "polyglot project stays inside the hook limit", spec: Spec[payload]{
				Index: idx, Facts: polyglot, Languages: polyglot.languages,
			},
			want: []string{
				"Rules digest for go code", "Rules digest for dart code",
				"Rules digest for python code", "cut at the size limit",
			},
		},
		{
			name: "the budget is split so a second language keeps its digest", spec: Spec[payload]{
				Index:     idx,
				Languages: []language.ID{language.Dart, language.Svelte, language.TypeScript},
				Facts: projectFacts{languages: []language.ID{
					language.Dart, language.Svelte, language.TypeScript,
				}},
			},
			want:     []string{"Rules digest for dart code", "Rules digest for svelte code"},
			wantMiss: []string{"left out (size limit)"},
		},
		{
			name: "skipped host", spec: Spec[payload]{
				Index: idx, Facts: polyglot, Languages: polyglot.languages, Skip: true,
			},
			wantMiss: []string{"Rules digest"},
		},
		{name: "no facts", spec: Spec[payload]{Index: idx}, wantMiss: []string{"Rules digest"}},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			rows := Rows(testCase.spec)
			emission, produceErr := rows[0].Produce(payload{})
			if produceErr != nil {
				t.Fatalf("Produce() error = %v", produceErr)
			}
			if len(emission.Text) > 7000 {
				t.Errorf("digest is %d bytes, over the 7000-byte hook budget", len(emission.Text))
			}
			for _, want := range testCase.want {
				if !strings.Contains(emission.Text, want) {
					t.Errorf("digest missing %q:\n%s", want, emission.Text)
				}
			}
			for _, miss := range testCase.wantMiss {
				if strings.Contains(emission.Text, miss) {
					t.Errorf("digest holds %q:\n%s", miss, emission.Text)
				}
			}
		})
	}
}

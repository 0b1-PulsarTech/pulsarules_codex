package render

import (
	"errors"
	"slices"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestMergeSections_CanonicalOrder(t *testing.T) {
	t.Parallel()

	sources := []source{
		{name: "Effective Go", sections: map[string]string{"must": "a-must"}},
		{
			name:     "Naming",
			sections: map[string]string{"must": "b-must", "forbidden": "b-forbidden"},
		},
	}
	merged := mergeSections(sources)
	if len(merged) != 2 {
		t.Fatalf("expected Must + Forbidden, got %d sections", len(merged))
	}
	if merged[0].Heading != "Must" || len(merged[0].Items) != 2 {
		t.Errorf("first section = %+v, want Must with 2 items", merged[0])
	}
	if merged[0].Items[0].Name != "Effective Go" || merged[0].Items[1].Name != "Naming" {
		t.Errorf("Must items out of source order: %+v", merged[0].Items)
	}
	if merged[1].Heading != "Forbidden" || len(merged[1].Items) != 1 {
		t.Errorf("second section = %+v, want Forbidden with 1 item", merged[1])
	}
}

func TestMergeSources_UnknownComposition(t *testing.T) {
	t.Parallel()

	const wantPrefix = `unknown composition: subagent "agent" composes unknown `
	testCases := []struct {
		name     string
		rules    []string
		patterns []string
		want     string
	}{
		{"rule", []string{"nope"}, nil, wantPrefix + `rule "nope"`},
		{"pattern", nil, []string{"nope"}, wantPrefix + `pattern "nope"`},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			_, err := mergeSources(newBodyParser(), &knowledge.Index{}, composition{
				owner: `subagent "agent"`, rules: testCase.rules, patterns: testCase.patterns,
			})
			if !errors.Is(err, ErrUnknownComposition) || err.Error() != testCase.want {
				t.Fatalf("err = %v, want %q", err, testCase.want)
			}
		})
	}
}

func TestSectionKeys_FollowCanonicalOrder(t *testing.T) {
	t.Parallel()

	want := []string{
		"when", "catalog", "must", "recipe", "approved", "rejected",
		"examples", "forbidden", "validation", "outputs",
	}
	if got := SectionKeys(); !slices.Equal(got, want) {
		t.Fatalf("SectionKeys() = %v, want %v", got, want)
	}
	for pos, canonical := range canonicalSections() {
		if SectionKeys()[pos] != canonical.Key {
			t.Errorf("key %d = %q, canonical %q", pos, SectionKeys()[pos], canonical.Key)
		}
	}
}

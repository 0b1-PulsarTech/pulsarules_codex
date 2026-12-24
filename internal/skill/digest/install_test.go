package digest

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestForSkills(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("load embedded knowledge: %v", err)
	}
	testCases := []struct {
		name     string
		ids      []string
		first    []string
		budget   int
		want     []string
		wantMiss []string
		wantLead string
	}{
		{
			name: "a neutral skill joins the installed language, not every language",
			ids:  []string{"go-style", "code-minimalism"}, budget: MaxBytes,
			want: []string{"Rules digest for go code", "code-minimalism:", "go-style:"},
			wantMiss: []string{
				"Rules digest for dart", "Rules digest for python",
				"integration-tests:",
			},
		},
		{
			name: "two languages give two sections",
			ids:  []string{"go-style", "py-style"}, budget: 2 * MaxBytes,
			want: []string{"Rules digest for go code", "Rules digest for python code"},
		},
		{
			name:   "past the budget a language becomes a pointer",
			ids:    []string{"go-style", "py-style"},
			budget: 1,
			want: []string{
				"Rules digest for go left out (size limit); load skills: go-style.",
				"Rules digest for python left out (size limit)",
			},
		},
		{
			name: "the project's language leads and takes the budget first",
			ids:  []string{"go-style", "py-style"}, first: []string{"python"}, budget: 4500,
			want:     []string{"the rest is in: go-style"},
			wantMiss: []string{"the rest is in: py-style"},
			wantLead: "Rules digest for python code",
		},
		{
			name:   "no digest skill gives nothing",
			ids:    []string{"commits", "code-minimalism"},
			budget: MaxBytes,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()
			got, buildErr := ForSkills(idx, Selection{IDs: testCase.ids, First: testCase.first},
				testCase.budget)
			if buildErr != nil {
				t.Fatalf("ForSkills() error = %v", buildErr)
			}
			if !strings.HasPrefix(got, testCase.wantLead) {
				t.Errorf("digest opens with %.60q, want %q", got, testCase.wantLead)
			}
			if len(testCase.want) == 0 && testCase.wantLead == "" && got != "" {
				t.Fatalf("ForSkills() = %q, want nothing", got)
			}
			for _, want := range testCase.want {
				if !strings.Contains(got, want) {
					t.Errorf("digest missing %q:\n%s", want, got)
				}
			}
			for _, miss := range testCase.wantMiss {
				if strings.Contains(got, miss) {
					t.Errorf("digest holds %q:\n%s", miss, got)
				}
			}
		})
	}
}

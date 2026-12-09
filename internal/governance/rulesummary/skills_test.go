package rulesummary

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func TestAttach_Skills(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name       string
		hit        finding.Finding
		wantSkill  string
		wantAbsent string
	}{
		{
			name:       "a dart file names the dart skill",
			hit:        finding.Finding{AnalyzerID: "import-groups", File: "lib/a.dart"},
			wantSkill:  "dart-style",
			wantAbsent: "go-style",
		},
		{
			name:       "a go file never names a dart skill",
			hit:        finding.Finding{AnalyzerID: "import-groups", File: "internal/a.go"},
			wantSkill:  "go-style",
			wantAbsent: "dart-style",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			hits := Attach(loadIndex(t), testRules(), allInstalled)([]finding.Finding{testCase.hit})
			skills := strings.Split(hits[0].Skills, ", ")
			if !slices.Contains(skills, testCase.wantSkill) {
				t.Errorf("skills %v lack %q", skills, testCase.wantSkill)
			}
			if slices.Contains(skills, testCase.wantAbsent) {
				t.Errorf("skills %v name %q", skills, testCase.wantAbsent)
			}
		})
	}
}

func TestAttach_NoRuleNoSkills(t *testing.T) {
	t.Parallel()

	hits := Attach(
		loadIndex(t),
		testRules(),
		allInstalled,
	)(
		[]finding.Finding{{AnalyzerID: "unknown-analyzer"}},
	)
	if hits[0].Skills != "" {
		t.Fatalf("skills = %v, want none", hits[0].Skills)
	}
}

func allInstalled(string) bool { return true }

func TestAttach_OnlyInstalledSkills(t *testing.T) {
	t.Parallel()

	hit := finding.Finding{AnalyzerID: "import-groups", File: "internal/a.go"}
	testCases := []struct {
		name      string
		installed func(string) bool
		want      string
	}{
		{"nothing installed", func(string) bool { return false }, ""},
		{"no predicate", nil, ""},
		{"only go-style", func(id string) bool { return id == "go-style" }, "go-style"},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			hits := Attach(loadIndex(t), testRules(), testCase.installed)([]finding.Finding{hit})
			if hits[0].Skills != testCase.want {
				t.Errorf("skills = %q, want %q", hits[0].Skills, testCase.want)
			}
		})
	}
}

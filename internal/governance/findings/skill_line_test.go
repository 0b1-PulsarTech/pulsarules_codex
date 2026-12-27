package findings

import (
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
)

func skilledFinding(file string, skills ...string) finding.Finding {
	hit := locatedFinding()
	hit.File = file
	hit.Skills = strings.Join(skills, ", ")
	return hit
}

func TestReport_TextSkillLine(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		findings []finding.Finding
		layout   Layout
		want     string
	}{
		{
			name:     "cli prints the skill after the rule",
			findings: []finding.Finding{skilledFinding("a.go", "go-style", "comments")},
			layout:   CLI(),
			want: "[WARNING] file-size: file is too long (a.go:42)\n" +
				"  → split it\n" +
				"  rule: Keep functions short and files under one concept.\n" +
				"  skill: go-style, comments\n",
		},
		{
			name:     "hook prints the skill without the rule",
			findings: []finding.Finding{skilledFinding("a.go", "go-style")},
			layout:   Hook(),
			want: "  [warning] file-size: file is too long (a.go:42)\n" +
				"    → split it\n" +
				"    skill: go-style\n",
		},
		{
			name:     "no skill keeps the output byte-identical",
			findings: []finding.Finding{skilledFinding("a.go")},
			layout:   CLI(),
			want: "[WARNING] file-size: file is too long (a.go:42)\n" +
				"  → split it\n" +
				"  rule: Keep functions short and files under one concept.\n",
		},
		{
			name: "a group unions the skills of its findings",
			findings: []finding.Finding{
				skilledFinding("a.go", "go-style"),
				skilledFinding("b.dart", "dart-style", "go-style"),
			},
			layout: Compact(5),
			want: "[WARNING] file-size: 2 finding(s)\n" +
				"  rule: Keep functions short and files under one concept.\n" +
				"  skill: go-style, dart-style\n" +
				"  hint: split it\n" +
				"  a.go:42 file is too long\n" +
				"  b.dart:42 file is too long\n",
		},
		{
			name:     "hook group prints the skill line",
			findings: []finding.Finding{skilledFinding("a.go", "go-style")},
			layout:   HookCompact(5),
			want: "  [warning] file-size: 1 finding(s)\n" +
				"    skill: go-style\n" +
				"    hint: split it\n" +
				"    a.go:42 file is too long\n",
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			got := Report{Findings: testCase.findings}.Text(testCase.layout, "")
			if got != testCase.want {
				t.Fatalf("Report.Text() =\n%q\nwant\n%q", got, testCase.want)
			}
		})
	}
}

func TestSARIF_SkillsProperty(t *testing.T) {
	t.Parallel()

	with, err := Report{Findings: []finding.Finding{skilledFinding("a.go", "go-style")}}.SARIF("v")
	if err != nil {
		t.Fatalf("sarif: %v", err)
	}
	if !strings.Contains(string(with), `"properties": {`+"\n"+`            "skills": "go-style"`) {
		t.Errorf("skills property missing:\n%s", with)
	}
	without, err := Report{Findings: []finding.Finding{skilledFinding("a.go")}}.SARIF("v")
	if err != nil {
		t.Fatalf("sarif: %v", err)
	}
	if strings.Contains(string(without), "properties") {
		t.Errorf("a finding without a skill must carry no properties:\n%s", without)
	}
}

func TestSARIF_ReminderProperty(t *testing.T) {
	t.Parallel()

	hit := skilledFinding("a.go")
	hit.IsReminder = true
	doc, err := Report{Findings: []finding.Finding{hit}}.SARIF("v")
	if err != nil {
		t.Fatalf("sarif: %v", err)
	}
	if want := `"properties": {` + "\n" + `            "reminder": true`; !strings.Contains(
		string(doc),
		want,
	) {
		t.Errorf("reminder property missing:\n%s", doc)
	}
}

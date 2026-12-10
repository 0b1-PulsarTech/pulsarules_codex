package registry

import (
	"slices"
	"strings"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func TestRuleAnalyzersCheck(t *testing.T) {
	t.Parallel()

	registered := specIDs()
	if len(registered) == 0 {
		t.Fatal("expected at least one registered analyzer id")
	}
	knownID := registered[0]

	testCases := []struct {
		name    string
		rule    knowledge.Rule
		wantErr string
	}{
		{
			name: "known analyzer id passes",
			rule: knowledge.Rule{ID: "r", Analyzers: []string{knownID}},
		},
		{
			name:    "unknown analyzer id fails",
			rule:    knowledge.Rule{ID: "r", Analyzers: []string{"ghost-analyzer"}},
			wantErr: `rule "r" declares unknown analyzer "ghost-analyzer"`,
		},
		{
			name: "no analyzers declared passes",
			rule: knowledge.Rule{ID: "r"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx := &knowledge.Index{Rules: []knowledge.Rule{testCase.rule}}
			problems := RuleAnalyzersCheck(idx)

			if testCase.wantErr == "" {
				if len(problems) != 0 {
					t.Fatalf("expected no problems, got %v", problems)
				}
				return
			}
			if len(problems) != 1 || !strings.Contains(problems[0], testCase.wantErr) {
				t.Fatalf("expected one problem containing %q, got %v", testCase.wantErr, problems)
			}
		})
	}
}

func TestRuleAnalyzersCheck_EmbeddedKnowledge(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if problems := RuleAnalyzersCheck(idx); len(problems) != 0 {
		t.Errorf("embedded rules should declare only registered analyzers, got %v", problems)
	}
}

func TestRuleAnalyzersCheck_EnforcedBy(t *testing.T) {
	t.Parallel()

	known := specIDs()[0]
	testCases := []struct {
		name       string
		enforcedBy map[string][]string
		want       []string
	}{
		{
			name:       "a known anchor and analyzer pass",
			enforcedBy: map[string][]string{"role-suffix": {known}},
		},
		{
			name:       "an unknown anchor fails",
			enforcedBy: map[string][]string{"99": {known}},
			want:       []string{`rule "package-roles" enforced_by names unknown clause "99"`},
		},
		{
			name:       "an unknown analyzer fails",
			enforcedBy: map[string][]string{"role-suffix": {"ghost-analyzer"}},
			want: []string{
				`rule "package-roles" enforced_by "role-suffix" names unknown analyzer "ghost-analyzer"`,
			},
		},
		{
			name:       "a golangci-lint linter the rule lists passes",
			enforcedBy: map[string][]string{"role-suffix": {"golangci-lint:nakedret"}},
		},
		{
			name:       "a golangci-lint entry without a linter fails",
			enforcedBy: map[string][]string{"role-suffix": {"golangci-lint"}},
			want: []string{
				`rule "package-roles" enforced_by "role-suffix" must name a linter as "golangci-lint:<linter>"`,
			},
		},
		{
			name:       "a linter the rule does not list fails",
			enforcedBy: map[string][]string{"role-suffix": {"golangci-lint:ghost"}},
			want: []string{
				`rule "package-roles" enforced_by "role-suffix" names linter "ghost" the rule does not list`,
			},
		},
		{
			name:       "a linter on another analyzer fails",
			enforcedBy: map[string][]string{"role-suffix": {known + ":nakedret"}},
			want: []string{
				`rule "package-roles" enforced_by "role-suffix" gives a linter to "` + known + `", not golangci-lint`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx, _, err := knowledge.Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			for pos := range idx.Rules {
				if idx.Rules[pos].ID == "package-roles" {
					idx.Rules[pos].EnforcedBy = testCase.enforcedBy
					idx.Rules[pos].Linters = []string{"nakedret"}
				}
			}
			got := RuleAnalyzersCheck(idx)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("problems = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestRuleAnalyzersCheck_Judgment(t *testing.T) {
	t.Parallel()

	known := specIDs()[0]
	testCases := []struct {
		name       string
		judgment   []string
		enforcedBy map[string][]string
		want       []string
	}{
		{name: "a known anchor passes", judgment: []string{"role-suffix"}},
		{
			name:     "an unknown anchor fails",
			judgment: []string{"99"},
			want:     []string{`rule "package-roles" judgment names unknown clause "99"`},
		},
		{
			name:       "mapped and judgment fails",
			judgment:   []string{"role-suffix"},
			enforcedBy: map[string][]string{"role-suffix": {known}},
			want: []string{
				`rule "package-roles" clause "role-suffix" is both enforced_by and judgment`,
			},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			idx, _, err := knowledge.Load("")
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			for pos := range idx.Rules {
				if idx.Rules[pos].ID == "package-roles" {
					idx.Rules[pos].Judgment = testCase.judgment
					idx.Rules[pos].EnforcedBy = testCase.enforcedBy
				}
			}
			got := RuleAnalyzersCheck(idx)
			if !slices.Equal(got, testCase.want) {
				t.Errorf("problems = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestDescriptorRule_ListsTheAnalyzer(t *testing.T) {
	t.Parallel()

	idx, _, err := knowledge.Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	for _, spec := range specs() {
		if spec.Rule == "" {
			continue
		}
		rule, found := idx.Rule(spec.Rule)
		if !found {
			t.Errorf("%s: rule %q is not in the knowledge catalog", spec.ID, spec.Rule)
			continue
		}
		if !slices.Contains(rule.Analyzers, spec.ID) {
			t.Errorf("%s: rule %q lists analyzers %v", spec.ID, spec.Rule, rule.Analyzers)
		}
	}
}

package knowledge

import (
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestClauseSubset_CarriesOwnForbiddenCheckAndExamples(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	testCases := []struct {
		name      string
		rule      string
		clause    string
		wantIn    []string
		wantNotIn []string
	}{
		{
			name:   "review verdict",
			rule:   "review-findings",
			clause: "first-line-verdict",
			wantIn: []string{
				"A verdict of MERGE with a High or Medium finding open.",
				"The first line carries the counts and the verdict",
			},
			wantNotIn: []string{
				"Editing any file while reviewing.",
				"The claimed scenarios were run",
			},
		},
		{
			name: "read-only review", rule: "review-findings", clause: "read-means-read",
			wantIn:    []string{"Editing any file while reviewing."},
			wantNotIn: []string{"A verdict of MERGE"},
		},
		{
			name:   "errors example",
			rule:   "errors",
			clause: "wrap-adds-context",
			wantIn: []string{
				"a wrap that says what failed",
				"return fmt.Errorf(\"save thing: %w\", err)",
			},
			wantNotIn: []string{"a verb-led wrap, a sentinel check"},
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			t.Parallel()

			body, _, subErr := idx.ClauseSubset(testCase.rule, []string{testCase.clause})
			if subErr != nil {
				t.Fatalf("ClauseSubset: %v", subErr)
			}
			for _, want := range testCase.wantIn {
				if !strings.Contains(body, want) {
					t.Errorf("subset lacks %q:\n%s", want, body)
				}
			}
			for _, bad := range testCase.wantNotIn {
				if strings.Contains(body, bad) {
					t.Errorf("subset holds %q:\n%s", bad, body)
				}
			}
		})
	}
}

type clauseSubsetCase struct {
	skill string
	rule  string
	want  []string
}

func clauseSubsetCases() []clauseSubsetCase {
	return []clauseSubsetCase{
		{"design-patterns", "dependency-injection", []string{
			"consumer-declared-interfaces", "singleton-or-factory", "bootstrap-owns-selection",
			"constructors-take-dependencies", "injector-built-once", "decorate-unowned-binds",
			"keep-duck-typing-enabled", "register-constructors-only", "inject-at-resolve-time",
		}},
		{"design-patterns", "types", []string{
			"named-structs", "consumer-ports", "ireturn", "closed-variants", "composition",
		}},
		{"external-provider", "http-clients", []string{
			"single-http-gateway", "client-interface", "calls-respect-context-and-timeout",
			"client-never-retries", "cache-at-call-site", "every-client-has-timeout",
			"escape-path-segments",
		}},
		{"external-provider", "dependency-injection", []string{
			"register-constructors-only", "consumer-declared-interfaces", "repository-di-bindings",
			"bootstrap-owns-selection", "constructors-take-dependencies", "inject-at-resolve-time",
		}},
		{"owner-go-patterns", "naming", []string{
			"package-names", "no-stutter", "file-names", "port-names", "unique-type-names",
		}},
		{"owner-go-patterns", "types", []string{
			"named-structs", "consumer-ports", "ireturn", "closed-variants", "domain-scalars",
		}},
		{"owner-go-patterns", "errors", []string{
			"result-form", "wrap-with-cause", "match-by-kind", "closed-error-type",
			"status-at-transport", "raise-only-boot",
		}},
		{"owner-go-patterns", "dependency-injection", []string{
			"register-constructors-only", "consumer-declared-interfaces", "repository-di-bindings",
			"constructors-take-dependencies", "injector-built-once", "inject-at-resolve-time",
		}},
		{
			"rule-engine",
			"dependency-injection",
			[]string{
				"register-constructors-only",
				"consumer-declared-interfaces",
				"bootstrap-owns-selection",
				"constructors-take-dependencies",
				"inject-at-resolve-time",
			},
		},
		{"rest-adapter", "transport", []string{
			"handler-shape", "handler-use-case-separation", "wire-format-validation",
		}},
		{
			"usecase-layout",
			"transport",
			[]string{
				"use-case-imports-no-transport",
				"handler-use-case-separation",
				"wire-format-validation",
			},
		},
		{"usecase-layout", "authorization", []string{
			"enforce-at-call-site", "gate-is-authoritative",
		}},
		{"retry-backoff", "concurrency", []string{"cancel-param", "propagate"}},
		{"review-examples", "module-boundaries", []string{
			"functional-cohesion", "route-through-facade", "facade-contract-weak-connascence",
			"facade-collapses-fan-out", "split-module-out", "stay-on-main-sequence",
			"refactor-strong-connascence",
		}},
	}
}

func TestSkillClauseSubsets_ComposeOnlyListedClauses(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	testCases := clauseSubsetCases()
	for _, testCase := range testCases {
		t.Run(testCase.skill+" "+testCase.rule, func(t *testing.T) {
			t.Parallel()

			skill, ok := idx.Skill(testCase.skill)
			if !ok {
				t.Fatalf("skill %q missing", testCase.skill)
			}
			names := skill.ComposeClauses[testCase.rule]
			if !slices.Equal(names, testCase.want) {
				t.Fatalf("clauses = %v, want %v", names, testCase.want)
			}
			_, ids, subErr := idx.ClauseSubset(testCase.rule, names)
			if subErr != nil {
				t.Fatalf("ClauseSubset: %v", subErr)
			}
			got := slices.Sorted(slices.Values(ids))
			want := slices.Sorted(slices.Values(testCase.want))
			if !slices.Equal(got, want) {
				t.Errorf("resolved %v, want %v", ids, testCase.want)
			}
		})
	}
}

func TestSkillClauseSubsets_ExamplesCarryNoLiteralClauseNumber(t *testing.T) {
	t.Parallel()

	idx, _, err := Load("")
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	literal := regexp.MustCompile(`(?m)^Clauses? \d.*$`)
	for _, skill := range idx.SkillsOrdered() {
		for rule := range skill.ComposeClauses {
			t.Run(skill.ID+" "+rule, func(t *testing.T) {
				t.Parallel()

				have, ok := idx.familyRules[rule]
				if !ok || have.member.Examples == nil {
					t.Skip("no family examples")
				}
				if caption := literal.FindString(have.member.Examples.Text); caption != "" {
					t.Errorf("literal caption in %s: %q", have.member.Examples.Path, caption)
				}
			})
		}
	}
}

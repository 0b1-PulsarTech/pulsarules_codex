package rulesummary

import (
	"path/filepath"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Attach(
	index *knowledge.Index, defaults map[string]string, installed func(id string) bool,
) func([]finding.Finding) []finding.Finding {
	return func(findings []finding.Finding) []finding.Finding {
		// A nil index is accepted and leaves the findings untouched.
		if index == nil {
			return findings
		}
		rules := newResolver(index, defaults)
		for idx := range findings {
			hit := &findings[idx]
			if hit.RuleSummary != "" {
				continue
			}
			if hit.RuleID == "" {
				hit.RuleID = rules.resolve(hit.AnalyzerID, hit.File)
			}
			if hit.RuleID != "" {
				hit.RuleSummary = index.Summary(knowledge.KindRule, hit.RuleID)
				hit.Skills = strings.Join(
					index.SkillsForRule(hit.RuleID, languageOf(hit.File), installed),
					", ",
				)
			}
		}
		return findings
	}
}

func lookupRule(rules map[string]string, analyzerID string) string {
	if rid, ok := rules[analyzerID]; ok {
		return rid
	}
	// A sub-ID such as "golangci-lint/gocyclo" or "control-flow/else" shares its base rule.
	if base, _, found := strings.Cut(analyzerID, "/"); found {
		return rules[base]
	}
	return ""
}

func languageOf(file string) string {
	return string(language.ForExtension(filepath.Ext(file)).ID)
}

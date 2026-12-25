package identifier

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type violation struct{ message, remedy string }

type roleRule struct {
	reporter finding.Reporter
	check    func(file *syntax.File, bound syntax.Name) (violation, bool)
}

func (analyzer *Analyzer) roleRules(cfg settings) []roleRule {
	return []roleRule{
		{reporter: analyzer.acronym, check: cfg.checkAcronym},
		{reporter: analyzer.port, check: checkPort},
		{reporter: analyzer.stutter, check: checkStutter},
	}
}

func checkRoles(fc pass.FileChange, file *syntax.File, rules []roleRule) []finding.Finding {
	var findings []finding.Finding
	for _, bound := range newFileIndex(file).checked {
		if bound.Exempt || bound.Alias {
			continue
		}
		for _, rule := range rules {
			if hit, isHit := rule.check(file, bound); isHit {
				found := rule.reporter.At(fc.Path, bound.Line, hit.message, hit.remedy)
				findings = append(findings, found)
			}
		}
	}
	return findings
}

package shadowing

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const needs = syntax.CapScopes

func (analyzer *Analyzer) analyzeScopes(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		return analyzer.judgeScopes(fc.Path, file.Scopes)
	})
}

func (analyzer *Analyzer) judgeScopes(path string, scopes []syntax.Scope) []finding.Finding {
	byID := make(map[int]syntax.Scope, len(scopes))
	for _, scope := range scopes {
		byID[scope.ID] = scope
	}
	var findings []finding.Finding
	for _, scope := range scopes {
		for _, name := range scope.Names {
			// The same "ok" exemption the Go walker makes for a comma-ok idiom.
			if name.Name == "ok" || !declaredOuter(byID, scope.Parent, name) {
				continue
			}
			findings = append(findings, analyzer.reporters.shadow.At(
				path,
				name.Line,
				fmt.Sprintf("%q shadows an outer %s", name.Name, originVariable),
				fmt.Sprintf("rename the inner %q to avoid shadowing", name.Name),
			))
		}
	}
	return findings
}

func declaredOuter(byID map[int]syntax.Scope, parent int, inner syntax.ScopeName) bool {
	for parent != 0 {
		outer, ok := byID[parent]
		if !ok {
			return false
		}
		for _, declared := range outer.Names {
			// A name is visible only after its declaration, as in the Go walker.
			if declared.Name == inner.Name && declared.Seq < inner.Seq {
				return true
			}
		}
		parent = outer.Parent
	}
	return false
}

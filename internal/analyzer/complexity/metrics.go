package complexity

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func isValueArgName(name string) bool {
	switch name {
	case "fallback", "def", "defaultValue":
		return true
	}
	return false
}

func checkFlags(
	fc pass.FileChange,
	fn syntax.Function,
	reporter finding.Reporter,
) []finding.Finding {
	const flagArgumentsRule = "flag-arguments"
	var findings []finding.Finding
	for _, flag := range fn.Flags {
		// A named bool reads as `name: true` at the call site, so it is not the defect.
		if flag.Named {
			continue
		}
		// Telling a default value from a mode switch needs data-flow analysis.
		if isValueArgName(flag.Name) {
			continue
		}
		hit := reporter.At(
			fc.Path,
			flag.Line,
			fmt.Sprintf("flag argument %q in %s", flag.Name, fn.Name),
			"split into two functions or use a typed enum",
		)
		hit.RuleID = flagArgumentsRule
		findings = append(findings, hit)
	}
	return findings
}

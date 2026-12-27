package controlflow

import (
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func checkNestedIfs(
	fc pass.FileChange,
	file *syntax.File,
	limit int,
	reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	for _, tree := range file.Ifs {
		weight := weightOf(tree)
		if weight < limit || file.IsWaived(tree.Line, NestifAlias) {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			tree.Line,
			fmt.Sprintf("nested if complexity %d, limit %d", weight, limit),
			"return early or move the inner ifs into a function",
		).Sized(finding.Size{
			Of: "nested ifs in " + file.Enclosing(tree.Line), Value: weight, IsAdvisory: true,
		}))
	}
	return findings
}

func weightOf(tree syntax.IfTree) int {
	// nestif's cost: an if adds the if arms around it, an else or else-if adds one at any depth.
	weight := tree.ElseArms
	for _, depth := range tree.NestedDepths {
		weight += depth
	}
	return weight
}

package controlflow

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type placedFinding struct {
	line int
	hit  finding.Finding
}

func bodyExitElses(
	fc pass.FileChange,
	file *syntax.File,
	reporter finding.Reporter,
) []placedFinding {
	var findings []placedFinding
	for _, branch := range file.Elses {
		// An else after an exit is reported once by exitSyntaxElses.
		if branch.Exit.Kind == syntax.ExitNone || branch.AfterExit {
			continue
		}
		message, suggestion := exitMessage(branch.Exit)
		findings = append(findings, placedFinding{
			line: branch.Line,
			hit:  reporter.At(fc.Path, branch.Exit.Line, message, suggestion),
		})
	}
	// An outer else follows the inner ones its then branch holds, but its fact comes first.
	slices.SortStableFunc(findings, func(left, right placedFinding) int {
		return cmp.Compare(left.line, right.line)
	})
	return findings
}

func exitMessage(exit syntax.Exit) (message, suggestion string) {
	switch exit.Kind {
	case syntax.ExitReturn:
		return "else block contains return; use early return instead",
			"remove else and return directly"
	case syntax.ExitPanic:
		return fmt.Sprintf("else block contains %s; %[1]s directly instead", exit.Token),
			fmt.Sprintf("remove else and %s directly", exit.Token)
	case syntax.ExitLoop:
		return "else block contains loop; restructure to avoid else",
			"move loop out of else or invert the condition"
	}
	return fmt.Sprintf("else block contains %s statement", exit.Token),
		"restructure to avoid branch inside else"
}

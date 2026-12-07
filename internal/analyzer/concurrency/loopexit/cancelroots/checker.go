package cancelroots

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Needs = syntax.CapCalls | syntax.CapFunctions | syntax.CapResults | syntax.CapComments

type Checker struct {
	position finding.Reporter
	fresh    finding.Reporter
}

func New(analyzerID string) Checker {
	return Checker{
		position: finding.NewReporter(
			analyzerID+"/position", finding.SeverityWarning, finding.CatAST,
		),
		fresh: finding.NewReporter(
			analyzerID+"/fresh-root", finding.SeverityWarning, finding.CatAST,
		),
	}
}

func (checker Checker) Check(path string, file *syntax.File) []finding.Finding {
	kind, ok := cancelTypes()[file.Language]
	if !ok {
		return nil
	}
	return append(checker.positions(path, file, kind), checker.freshRoots(path, file, kind)...)
}

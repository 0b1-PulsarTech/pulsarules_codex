package loopdefer

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "loop-defer"
	needs = syntax.CapCalls
)

type Analyzer struct {
	reporter finding.Reporter
}

type callShape struct {
	startLine, stopLine int
	callee, holder      string
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		var findings []finding.Finding
		var previous *syntax.Call
		for index := range file.Calls {
			call := &file.Calls[index]
			if !call.DeferredInLoop {
				previous = nil
				continue
			}
			if previous != nil && sameDeferredCall(*previous, *call) {
				continue
			}
			findings = append(findings, analyzer.report(fc.Path, call.Line))
			previous = call
		}
		return findings
	})
}

func shapeOf(call syntax.Call) callShape {
	return callShape{
		startLine: call.Line, stopLine: call.EndLine, callee: call.Name, holder: call.Receiver,
	}
}

func sameDeferredCall(left, right syntax.Call) bool {
	if shapeOf(left) != shapeOf(right) || len(left.Args) != len(right.Args) {
		return false
	}
	for index := range left.Args {
		if left.Args[index].Text != right.Args[index].Text {
			return false
		}
	}
	return true
}

func (analyzer *Analyzer) report(path string, line int) finding.Finding {
	return analyzer.reporter.At(
		path,
		line,
		"defer in a loop body runs when the function returns, not after each pass",
		"move the loop body to its own function so the defer runs once per pass",
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "safety", Needs: needs, Languages: []language.ID{language.Go},
		Summary:  "a defer inside a loop body runs only when the function returns",
		Severity: "warning",
	}
}

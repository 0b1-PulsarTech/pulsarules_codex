package fanoutsend

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "observer-fanout-send"

const needs = syntax.CapSends

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if strings.HasSuffix(fc.Path, "_test.go") {
			return nil
		}
		var findings []finding.Finding
		for _, send := range file.Sends {
			if isBlockingFanOut(send) {
				findings = append(findings, analyzer.report(fc.Path, send))
			}
		}
		return findings
	})
}

func isBlockingFanOut(send syntax.Send) bool {
	if send.Guard != syntax.SendBare || send.LoopRanged == "" {
		return false
	}
	if strings.HasPrefix(send.Channel, send.LoopRanged+"[") {
		return true
	}
	root, _, _ := strings.Cut(send.Channel, ".")
	root, _, _ = strings.Cut(root, "[")
	return slices.Contains(send.LoopBinding, root)
}

func (analyzer *Analyzer) report(path string, send syntax.Send) finding.Finding {
	return analyzer.reporter.At(
		path,
		send.Line,
		fmt.Sprintf(
			"blocking send to %s for each subscriber of %s; one stalled subscriber "+
				"stalls the whole fan-out",
			send.Channel, send.LoopRanged,
		),
		"send inside a select with a default case and evict or drop on a full buffer, "+
			"or give the send a cancel arm",
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "eventing", Needs: needs, Languages: []language.ID{language.Go},
		Summary:  "a bare channel send inside a range over subscribers",
		Severity: "warning",
	}
}

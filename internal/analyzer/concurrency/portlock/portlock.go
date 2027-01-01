package portlock

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "port-call-under-lock"
	needs = syntax.CapLockedCalls
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, call := range file.LockedCalls {
			if !isPort(call.Receiver, cfg.ports) || !isEvent(call.Method) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				call.Line,
				fmt.Sprintf(
					"%s.%s is called while %s is held",
					call.Receiver,
					call.Method,
					call.Lock,
				),
				"copy what the event needs, release the lock and then call the port",
			))
		}
		return findings
	})
}

func isPort(receiver string, ports []string) bool {
	return slices.ContainsFunc(strings.Split(receiver, "."), func(part string) bool {
		words := identwords.SplitLiteralLower(part)
		return len(words) > 0 && slices.Contains(ports, words[len(words)-1])
	})
}

func isEvent(method string) bool {
	words := identwords.SplitLiteralLower(method)
	if len(words) == 0 {
		return false
	}
	switch words[0] {
	case "record", "observe", "inc", "emit", "report", "succeeded", "failed", "started",
		"finished", "trace":
		return true
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "instrumentation-port", Needs: needs, Schema: schema(),
		Summary:   "an instrumentation port called while a lock is held",
		Severity:  "warning",
		Languages: []language.ID{language.Go},
	}
}

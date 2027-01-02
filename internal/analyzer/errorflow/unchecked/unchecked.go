package unchecked

import (
	"fmt"
	"path"
	"slices"
	"sync"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "unchecked-value"
	needs = syntax.CapEarlyUses | syntax.CapResults | syntax.CapFunctions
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
	// A change with no early read never pays for walking the repository.
	index := sync.OnceValue(func() calleeIndex { return indexCallees(ctx, cfg) })
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, use := range file.EarlyUses {
			if hasReceiver(use) && (!use.ErrorTested ||
				slices.Contains(cfg.partialNames, use.Name) || ctx.RepoUnitsPartial()) {
				continue
			}
			if !index().emptyOnFailure(file, use) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				use.Line,
				fmt.Sprintf(
					"%s is used before %s is checked; %s returns nothing usable when it fails",
					use.Value, use.Error, calleeName(use),
				),
				"check "+use.Error+" right after the call",
			))
		}
		return findings
	})
}

func hasReceiver(use failures.EarlyUse) bool {
	return use.Package == "" && (use.Receiver != "" || use.Via != "")
}

func calleeName(use failures.EarlyUse) string {
	call := syntax.Call{Name: use.Name, Receiver: use.Receiver, Via: use.Via}
	if use.Package != "" {
		call.Receiver = path.Base(use.Package)
	}
	return call.CalleePath()
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "errors", Needs: needs, Schema: schema(),
		Summary:   "a value used before the error that came with it is checked",
		Severity:  "warning",
		Languages: []language.ID{language.Go},
		ReadsRepo: true,
	}
}

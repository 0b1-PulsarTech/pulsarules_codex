package maporderleak

import (
	"fmt"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "map-order-leak"
	needs = syntax.CapUnorderedLoops
)

type Analyzer struct {
	reporter  finding.Reporter
	unordered map[language.ID][]syntax.Container
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter:  finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
		unordered: unordered(),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(cfg.testSupport).IsTest {
			return nil
		}
		var findings []finding.Finding
		kinds := analyzer.unordered[file.Language]
		for _, loop := range file.UnorderedLoops {
			if !slices.Contains(kinds, loop.Container) {
				continue
			}
			for _, app := range loop.Appends {
				if app.Leak == syntax.LeakNone || app.Sorted {
					continue
				}
				findings = append(findings, analyzer.reporter.At(
					fc.Path,
					loop.Line,
					message(loop, app),
					"sort the collected values before they leave, or collect into a sorted structure",
				))
			}
		}
		return findings
	})
}

func message(loop syntax.UnorderedLoop, app syntax.LoopAppend) string {
	return fmt.Sprintf(
		"%s is built from an unordered %s (%s) and reaches %s at line %d with no sort",
		app.Target, loop.Container, loop.Ranged, app.LeakDetail, app.LeakLine,
	)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "effective-go",
		Summary:   "values collected from an unordered map or set reach a result or writer unsorted",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     needs,
		Languages: []language.ID{language.Go, language.Python, language.Dart},
	}
}

package forbiddenimport

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const (
	ID              = "forbidden-import"
	paramImports    = "imports"
	paramAllowTests = "allow_tests"
	needs           = syntax.CapImports
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := schema().Decode(ctx.Params(ID))
	if len(cfg.imports) == 0 {
		return nil
	}
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.IsTest && cfg.isTestAllowed {
			return nil
		}
		return analyzer.checkFile(fc, file, cfg.imports)
	})
}

func (analyzer *Analyzer) checkFile(
	fc pass.FileChange, file *syntax.File, forbidden []string,
) []finding.Finding {
	const quotes = "\"'`"
	var findings []finding.Finding
	for _, spec := range file.Imports {
		got := strings.Trim(spec.Literal, quotes)
		covered := slices.ContainsFunc(forbidden, func(path string) bool {
			return got == path || strings.HasPrefix(got, path+"/")
		})
		if !covered {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path,
			spec.Line,
			fmt.Sprintf("import %q is forbidden in this project", got),
			"drop the import; the go-strict rule names the replacement",
		))
	}
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "go-strict",
		Summary:  "an import of a path the project forbids",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
	}
}

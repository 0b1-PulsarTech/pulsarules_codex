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
	params := ctx.Params(ID)
	forbidden := params.Strings(paramImports, nil)
	if len(forbidden) == 0 {
		return nil
	}
	allowTests := params.Bool(paramAllowTests, true)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.IsTest && allowTests {
			return nil
		}
		return analyzer.checkFile(fc, file, forbidden)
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
		ID:     ID,
		Rule:   "go-strict",
		Params: []string{paramImports, paramAllowTests},
		Needs:  needs,
	}
}

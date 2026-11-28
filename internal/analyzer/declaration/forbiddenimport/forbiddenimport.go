package forbiddenimport

import (
	"fmt"
	"go/ast"
	"go/token"
	"slices"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID              = "forbidden-import"
	paramImports    = "imports"
	paramAllowTests = "allow_tests"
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
	return ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		if fc.Generated || fc.IsTest && allowTests {
			return nil
		}
		return analyzer.checkFile(ctx.ASTCache.FileSet(), fc, file, forbidden)
	})
}

func (analyzer *Analyzer) checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, forbidden []string,
) []finding.Finding {
	var findings []finding.Finding
	for _, spec := range file.Imports {
		got, err := strconv.Unquote(spec.Path.Value)
		if err != nil || !slices.Contains(forbidden, got) {
			continue
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path,
			fset.Position(spec.Pos()).Line,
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
	}
}

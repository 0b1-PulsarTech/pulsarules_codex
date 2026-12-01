package secretlog

import (
	"fmt"
	"go/ast"
	"go/token"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "secret-log"

type Analyzer struct {
	reporter finding.Reporter
}

type fileScan struct {
	fset     *token.FileSet
	fc       pass.FileChange
	file     *ast.File
	reporter finding.Reporter
	imports  map[string]bool
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		return checkFile(ctx.ASTCache.FileSet(), fc, file, analyzer.reporter)
	})
}

func checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	if strings.HasSuffix(fc.Path, "_test.go") {
		return nil
	}
	scan := fileScan{
		fset: fset, fc: fc, file: file, reporter: reporter,
		imports: goast.AllImportNames(file),
	}
	var findings []finding.Finding
	for _, decl := range file.Decls {
		var loggers map[string]bool
		if fn, isFunc := decl.(*ast.FuncDecl); isFunc && fn.Body != nil {
			loggers = loggerVars(file, fn.Body)
		}
		findings = append(findings, scan.calls(decl, loggers)...)
	}
	return findings
}

func (scan fileScan) calls(root ast.Node, loggers map[string]bool) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(root, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !isLogCall(scan.file, call, loggers) {
			return true
		}
		for _, name := range secretArgs(scan.file, call.Args, scan.imports) {
			findings = append(findings, scan.reporter.At(
				scan.fc.Path,
				scan.fset.Position(call.Pos()).Line,
				fmt.Sprintf(
					"%q looks like a secret and reaches a log or print call; "+
						"logs and script output are stored and shared",
					name,
				),
				"log a redacted form, a length or nothing at all",
			))
		}
		return true
	})
	return findings
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "security"}
}

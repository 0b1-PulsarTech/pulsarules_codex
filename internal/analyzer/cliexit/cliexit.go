package cliexit

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "cli-exit-code"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	settings := readSettings(ctx.Params(ID))
	var findings []finding.Finding
	if ctx.Config != nil && len(ctx.ChangedFiles) > 0 {
		findings = append(findings, analyzer.invalid(settings)...)
	}
	return append(findings, ctx.EachGoFile(
		func(fc pass.FileChange, file *ast.File) []finding.Finding {
			if fc.IsTest || fc.Generated || !settings.paths.Match(fc.Path) {
				return nil
			}
			return analyzer.checkFile(ctx.ASTCache.FileSet(), fc, file, settings.allowed)
		},
	)...)
}

func (analyzer *Analyzer) invalid(settings settings) []finding.Finding {
	findings := make([]finding.Finding, 0, len(settings.problems))
	for _, problem := range settings.problems {
		findings = append(
			findings,
			analyzer.reporter.At(
				"",
				0,
				problem,
				"fix the cli-exit-code params in the analysis config",
			),
		)
	}
	return findings
}

func (analyzer *Analyzer) checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, allowed map[int]bool,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		name := exitName(file, call)
		if name == "" {
			return true
		}
		code, isLiteral := intLiteral(call.Args[0])
		if !isLiteral || allowed[code] {
			return true
		}
		findings = append(findings, analyzer.reporter.At(
			fc.Path,
			fset.Position(call.Pos()).Line,
			fmt.Sprintf("%s(%d) is outside the uniform CLI exit codes", name, code),
			"exit 0 on success, 1 on failure, 2 on a usage error",
		))
		return true
	})
	return findings
}

func exitName(file *ast.File, call *ast.CallExpr) string {
	for _, importPath := range []string{"os", "syscall"} {
		if goast.PkgCall(file, call, importPath, "Exit") {
			return importPath + ".Exit"
		}
	}
	return ""
}

func intLiteral(expr ast.Expr) (int, bool) {
	sign := 1
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && (unary.Op == token.SUB || unary.Op == token.ADD) {
		if unary.Op == token.SUB {
			sign = -1
		}
		expr = ast.Unparen(unary.X)
	}
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	value, err := strconv.ParseInt(lit.Value, 0, 32)
	if err != nil {
		return 0, false
	}
	return sign * int(value), true
}

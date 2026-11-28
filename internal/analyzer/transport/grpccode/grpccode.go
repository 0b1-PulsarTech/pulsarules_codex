package grpccode

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "grpc-unknown-code"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		if fc.IsTest {
			return nil
		}
		return checkFile(ctx.ASTCache.FileSet(), fc, file, analyzer.reporter)
	})
}

func checkFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		for _, expr := range producedValues(node) {
			if !isUnknown(file, expr) {
				continue
			}
			findings = append(findings, reporter.At(
				fc.Path,
				fset.Position(expr.Pos()).Line,
				"codes.Unknown tells the caller nothing about the failure",
				"map the domain error to a specific code such as InvalidArgument, NotFound or Internal",
			))
		}
		return true
	})
	return findings
}

func producedValues(node ast.Node) []ast.Expr {
	switch typed := node.(type) {
	case *ast.CallExpr:
		return typed.Args
	case *ast.ReturnStmt:
		return typed.Results
	case *ast.AssignStmt:
		return typed.Rhs
	case *ast.ValueSpec:
		return typed.Values
	case *ast.KeyValueExpr:
		return []ast.Expr{typed.Value}
	case *ast.CompositeLit:
		return typed.Elts
	case *ast.SendStmt:
		return []ast.Expr{typed.Value}
	}
	return nil
}

func isUnknown(file *ast.File, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	switch expr.(type) {
	case *ast.SelectorExpr, *ast.Ident:
		return goast.PkgRef(file, expr, "google.golang.org/grpc/codes", "Unknown")
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "grpc"}
}

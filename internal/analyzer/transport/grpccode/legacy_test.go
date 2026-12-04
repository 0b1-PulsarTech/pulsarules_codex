package grpccode

import (
	"go/ast"
	"go/token"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/oracletest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestFindingsMatchLegacyGoWalk(t *testing.T) {
	t.Parallel()

	corpus := oracletest.NewCorpus(t, map[string]string{"synthetic.go": syntheticGo()})
	reporter := NewAnalyzer().reporter
	var legacy []finding.Finding
	for _, fc := range corpus.Changes() {
		if !fc.IsTest {
			legacy = append(
				legacy,
				legacyCheckFile(corpus.Cache.FileSet(), fc, corpus.Cache.Get(fc.Path), reporter)...)
		}
	}
	oracletest.RequireSame(t, legacy, NewAnalyzer().Analyze(corpus.Context()))
}

func syntheticGo() string {
	return `package synthetic

import (
	"google.golang.org/grpc/codes"
	. "google.golang.org/grpc/codes"
)

func run(ch chan codes.Code, code codes.Code) (codes.Code, error) {
	ch <- codes.Unknown
	_ = map[string]codes.Code{"a": (codes.Unknown)}
	if code == codes.Unknown {
		return Unknown, nil
	}
	check(Unknown, codes.Internal)
	return codes.Unknown, nil
}
`
}

func legacyCheckFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		for _, expr := range legacyProducedValues(node) {
			if !legacyIsUnknown(file, expr) {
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

func legacyProducedValues(node ast.Node) []ast.Expr {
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

func legacyIsUnknown(file *ast.File, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	switch expr.(type) {
	case *ast.SelectorExpr, *ast.Ident:
		return goast.PkgRef(file, expr, "google.golang.org/grpc/codes", "Unknown")
	}
	return false
}

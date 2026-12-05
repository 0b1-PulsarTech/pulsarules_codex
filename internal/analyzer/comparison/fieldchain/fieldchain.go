package fieldchain

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID               = "field-chain-compare"
	paramMinFields   = "min_fields"
	defaultMinFields = 3
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	goFindings := ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		if fc.Generated {
			return nil
		}
		cfg, _ := schema().Decode(ctx.ParamsAt(ID, fc.Path))
		scan := fileScan{
			fset:      ctx.ASTCache.FileSet(),
			fc:        fc,
			reporter:  analyzer.reporter,
			minFields: cfg.minFields,
		}
		return scan.check(file)
	})
	return append(goFindings, analyzer.analyzeUnits(ctx)...)
}

type fileScan struct {
	fset      *token.FileSet
	fc        pass.FileChange
	reporter  finding.Reporter
	minFields int
}

func (scan fileScan) check(file *ast.File) []finding.Finding {
	var findings []finding.Finding
	inner := map[*ast.BinaryExpr]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		chain, ok := node.(*ast.BinaryExpr)
		if !ok || inner[chain] || (chain.Op != token.LOR && chain.Op != token.LAND) {
			return true
		}
		root, count := widestRoot(chain, inner)
		if count >= scan.minFields {
			findings = append(findings, scan.reporter.At(
				scan.fc.Path,
				scan.fset.Position(chain.Pos()).Line,
				fmt.Sprintf("%d fields of %s are compared one by one", count, root),
				"build the whole expected value and compare it with == or !=; for a "+
					"non-comparable type use slices.Equal or maps.Equal per field",
			))
		}
		return true
	})
	return findings
}

func widestRoot(chain *ast.BinaryExpr, inner map[*ast.BinaryExpr]bool) (string, int) {
	fieldsByRoot := map[string]map[string]bool{}
	for _, operand := range flatten(chain, chain.Op, inner) {
		field, ok := comparedField(operand, chain.Op)
		if !ok {
			continue
		}
		root := types.ExprString(field.X)
		if fieldsByRoot[root] == nil {
			fieldsByRoot[root] = map[string]bool{}
		}
		fieldsByRoot[root][field.Sel.Name] = true
	}
	widest, count := "", 0
	for root, fields := range fieldsByRoot {
		if len(fields) > count || (len(fields) == count && root < widest) {
			widest, count = root, len(fields)
		}
	}
	return widest, count
}

func flatten(expr ast.Expr, op token.Token, inner map[*ast.BinaryExpr]bool) []ast.Expr {
	expr = ast.Unparen(expr)
	binary, ok := expr.(*ast.BinaryExpr)
	if !ok || binary.Op != op {
		return []ast.Expr{expr}
	}
	inner[binary] = true
	return append(flatten(binary.X, op, inner), flatten(binary.Y, op, inner)...)
}

func comparedField(operand ast.Expr, chainOp token.Token) (*ast.SelectorExpr, bool) {
	wantOp, negatedEqual := token.EQL, false
	if chainOp == token.LOR {
		wantOp, negatedEqual = token.NEQ, true
	}
	if not, ok := operand.(*ast.UnaryExpr); ok && not.Op == token.NOT {
		if !negatedEqual {
			return nil, false
		}
		return equalCallField(ast.Unparen(not.X))
	}
	if binary, ok := operand.(*ast.BinaryExpr); ok && binary.Op == wantOp {
		return fieldOperand(binary)
	}
	if negatedEqual {
		return nil, false
	}
	return equalCallField(operand)
}

func equalCallField(expr ast.Expr) (*ast.SelectorExpr, bool) {
	const equalName = "Equal"
	call, ok := expr.(*ast.CallExpr)
	if !ok || len(call.Args) != 1 {
		return nil, false
	}
	method, ok := call.Fun.(*ast.SelectorExpr)
	if !ok || method.Sel.Name != equalName {
		return nil, false
	}
	field, ok := method.X.(*ast.SelectorExpr)
	return field, ok
}

func fieldOperand(binary *ast.BinaryExpr) (*ast.SelectorExpr, bool) {
	if isZeroLiteral(binary.X) || isZeroLiteral(binary.Y) {
		return nil, false
	}
	if field, ok := binary.X.(*ast.SelectorExpr); ok {
		return field, true
	}
	// The value under test sits on the left; the right side holds what it is compared to, often
	// another table row field, so it counts only behind a literal on the left.
	if _, literal := ast.Unparen(binary.X).(*ast.BasicLit); !literal {
		return nil, false
	}
	field, ok := binary.Y.(*ast.SelectorExpr)
	return field, ok
}

func isZeroLiteral(expr ast.Expr) bool {
	switch literal := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return literal.Name == "nil" || literal.Name == "false"
	case *ast.BasicLit:
		return literal.Value == `""` || literal.Value == "0" || literal.Value == "``"
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "types",
		Summary:  "a comparison that checks min_fields fields one by one",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}

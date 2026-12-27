package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/namechain"
)

func (run *scan) producedRefs(node *ast.Node) {
	switch node.Kind {
	case ast.KindCallExpression, ast.KindNewExpression:
		for _, arg := range node.Arguments() {
			run.ref(arg)
		}
	case ast.KindReturnStatement, ast.KindVariableDeclaration, ast.KindPropertyAssignment:
		if value := valueOf(node); value != nil {
			run.ref(value)
		}
	case ast.KindArrayLiteralExpression:
		for _, element := range node.AsArrayLiteralExpression().Elements.Nodes {
			run.ref(element)
		}
	case ast.KindBinaryExpression:
		if binary := node.AsBinaryExpression(); binary.OperatorToken.Kind == ast.KindEqualsToken {
			run.ref(binary.Right)
		}
	}
}

func valueOf(node *ast.Node) *ast.Node {
	if node.Kind == ast.KindReturnStatement {
		return node.Expression()
	}
	return node.Initializer()
}

func (run *scan) ref(expr *ast.Node) {
	expr = unparen(expr)
	chain, ok := namechain.Of(expr)
	if !ok {
		return
	}
	bound, found := run.bound[chain[0]]
	if !found || (bound.member == "" && len(chain) == 1) {
		return
	}
	path := chain[1:]
	if bound.member != "" {
		path = append([]string{bound.member}, path...)
	}
	run.facts.Refs = append(run.facts.Refs, syntax.Ref{
		Line: run.lineAt(expr.Pos()), Package: bound.module,
		Name: strings.Join(path, "."), Produced: true,
	})
}

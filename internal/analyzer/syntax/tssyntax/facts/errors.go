package facts

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/facts/deadstatements"
)

type errorFacts struct {
	source  source
	throws  []syntax.Throw
	catches []syntax.Catch
	nulls   []syntax.NullResult
}

func (errs *errorFacts) visit(node *ast.Node) {
	switch node.Kind {
	case ast.KindThrowStatement:
		name := thrownType(node.Expression())
		errs.throws = append(errs.throws, syntax.Throw{
			Line:  errs.source.lineAt(node.Pos()),
			Kind:  syntax.ThrowRaise,
			Type:  name,
			Grade: gradeOf(name),
		})
	case ast.KindCatchClause:
		errs.catches = append(errs.catches, syntax.Catch{Line: errs.source.lineAt(node.Pos())})
	case ast.KindCallExpression:
		errs.call(node)
	case ast.KindObjectLiteralExpression:
		errs.object(node)
	}
}

func thrownType(expression *ast.Node) string {
	if expression == nil || expression.Kind != ast.KindNewExpression {
		return ""
	}
	callee := expression.Expression()
	if callee.Kind != ast.KindIdentifier {
		return ""
	}
	return callee.Text()
}

func gradeOf(name string) syntax.ThrowGrade {
	switch name {
	case "":
		return ""
	case "Error", "TypeError", "RangeError", "ReferenceError", "SyntaxError", "EvalError",
		"URIError", "AggregateError", "DOMException":
		return syntax.ThrowGeneric
	}
	return syntax.ThrowSpecific
}

func (errs *errorFacts) call(node *ast.Node) {
	const (
		catchMethod     = "catch"
		frameworkMethod = "error"
		thisError       = "this.error"
	)

	callee := node.Expression()
	switch callee.Kind {
	case ast.KindIdentifier:
		if name := callee.Text(); name == frameworkMethod || name == "redirect" {
			errs.framework(node, name)
		}
	case ast.KindPropertyAccessExpression:
		name := callee.Name()
		if name.Text() == catchMethod {
			errs.catches = append(errs.catches, syntax.Catch{Line: errs.source.lineAt(name.Pos())})
		}
		if name.Text() == frameworkMethod && callee.Expression().Kind == ast.KindThisKeyword {
			errs.framework(node, thisError)
		}
	}
}

func (errs *errorFacts) framework(node *ast.Node, callee string) {
	errs.throws = append(errs.throws, syntax.Throw{
		Line: errs.source.lineAt(node.Pos()),
		Kind: syntax.ThrowFramework,
		Type: callee,
	})
}

func (errs *errorFacts) object(node *ast.Node) {
	const (
		valueField = "value"
		errorField = "error"
	)

	nulls := make(map[string]bool)
	for _, property := range node.AsObjectLiteralExpression().Properties.Nodes {
		if property.Kind != ast.KindPropertyAssignment ||
			property.Name().Kind == ast.KindComputedPropertyName {
			continue
		}
		if property.AsPropertyAssignment().Initializer.Kind == ast.KindNullKeyword {
			nulls[property.Name().Text()] = true
		}
	}
	if nulls[valueField] && nulls[errorField] {
		errs.nulls = append(errs.nulls, syntax.NullResult{Line: errs.source.lineAt(node.Pos())})
	}
}

func (src source) bodyExit(other *ast.Node) syntax.Exit {
	if other.Kind == ast.KindIfStatement {
		return syntax.Exit{}
	}
	body := []*ast.Node{other}
	if other.Kind == ast.KindBlock {
		body = other.Statements()
	}
	for _, stmt := range body {
		if kind, token := exitOf(stmt.Kind); kind != syntax.ExitNone {
			return syntax.Exit{Line: src.lineAt(stmt.Pos()), Kind: kind, Token: token}
		}
	}
	return syntax.Exit{}
}

func exitOf(kind ast.Kind) (syntax.ExitKind, string) {
	if exitKind, token := deadstatements.Leaving(kind); exitKind != syntax.ExitNone {
		return exitKind, token
	}
	switch kind {
	case ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement:
		return syntax.ExitLoop, "for"
	case ast.KindWhileStatement:
		return syntax.ExitLoop, "while"
	case ast.KindDoStatement:
		return syntax.ExitLoop, "do"
	}
	return syntax.ExitNone, ""
}

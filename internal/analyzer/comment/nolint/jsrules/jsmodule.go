package jsrules

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/core"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const maxDepth = 16

type jsModule struct {
	exported *ast.Node
	bindings map[string]*ast.Node
}

func parseModule(raw []byte) (module jsModule, isReadable bool) {
	// The config is never run, so any statement that could change the export makes it unreadable.
	text := string(raw)
	module = jsModule{bindings: map[string]*ast.Node{}}
	root := tsparse.Parse(text, core.ScriptKindTS)
	if tsparse.FirstError(root, text) != "" {
		return module, false
	}
	for _, statement := range root.Statements.Nodes {
		if !module.declare(statement) {
			return module, false
		}
	}
	return module, module.exported != nil
}

func (module *jsModule) declare(statement *ast.Node) bool {
	switch statement.Kind {
	case ast.KindImportDeclaration, ast.KindEmptyStatement,
		ast.KindTypeAliasDeclaration, ast.KindInterfaceDeclaration:
		return true
	case ast.KindVariableStatement:
		list := statement.AsVariableStatement().DeclarationList.AsVariableDeclarationList()
		for _, declaration := range list.Declarations.Nodes {
			module.bind(declaration.Name(), declaration.Initializer())
		}
		return true
	case ast.KindFunctionDeclaration:
		module.bind(statement.Name(), statement)
		return true
	case ast.KindExportAssignment:
		return !statement.AsExportAssignment().IsExportEquals &&
			module.export(statement.Expression())
	case ast.KindExpressionStatement:
		return module.assign(statement.Expression())
	}
	return false
}

func (module *jsModule) bind(name, value *ast.Node) {
	if name != nil && value != nil && name.Kind == ast.KindIdentifier {
		module.bindings[name.Text()] = value
	}
}

func (module *jsModule) export(value *ast.Node) bool {
	isFirst := module.exported == nil
	module.exported = value
	return isFirst
}

func (module *jsModule) assign(expression *ast.Node) bool {
	if expression.Kind == ast.KindStringLiteral {
		return true
	}
	if expression.Kind != ast.KindBinaryExpression {
		return false
	}
	binary := expression.AsBinaryExpression()
	return binary.OperatorToken.Kind == ast.KindEqualsToken &&
		dottedName(binary.Left) == "module.exports" && module.export(binary.Right)
}

func (module *jsModule) resolve(node *ast.Node) *ast.Node {
	for range maxDepth {
		switch {
		case node == nil:
			return nil
		case node.Kind == ast.KindParenthesizedExpression,
			node.Kind == ast.KindAsExpression, node.Kind == ast.KindSatisfiesExpression:
			node = node.Expression()
		case node.Kind == ast.KindIdentifier && module.bindings[node.Text()] != nil:
			node = module.bindings[node.Text()]
		default:
			return node
		}
	}
	return nil
}

func (module *jsModule) member(object *ast.Node, name string) *ast.Node {
	object = module.resolve(object)
	if object == nil || object.Kind != ast.KindObjectLiteralExpression {
		return nil
	}
	var value *ast.Node
	for _, property := range object.AsObjectLiteralExpression().Properties.Nodes {
		key, isNamed := propertyName(property)
		// A spread or a computed key may replace any property written before it.
		if !isNamed {
			value = nil
			continue
		}
		if key == name {
			value = propertyValue(property)
		}
	}
	return module.resolve(value)
}

func propertyName(property *ast.Node) (name string, isNamed bool) {
	if property.Kind == ast.KindSpreadAssignment || property.Name() == nil {
		return "", false
	}
	return literalText(property.Name())
}

func propertyValue(property *ast.Node) *ast.Node {
	switch property.Kind {
	case ast.KindPropertyAssignment:
		return property.Initializer()
	case ast.KindShorthandPropertyAssignment:
		return property.Name()
	case ast.KindMethodDeclaration:
		return property
	}
	return nil
}

func literalText(node *ast.Node) (text string, isLiteral bool) {
	if node == nil {
		return "", false
	}
	switch node.Kind {
	case ast.KindIdentifier, ast.KindStringLiteral,
		ast.KindNumericLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return node.Text(), true
	}
	return "", false
}

func dottedName(node *ast.Node) string {
	switch node.Kind {
	case ast.KindIdentifier:
		return node.Text()
	case ast.KindPropertyAccessExpression:
		if base := node.Expression(); base.Kind == ast.KindIdentifier {
			return base.Text() + "." + node.Name().Text()
		}
	}
	return ""
}

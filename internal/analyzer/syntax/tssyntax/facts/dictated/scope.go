package dictated

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func declarationNamed(use *ast.Node, text string) *ast.Node {
	for scope := use.Parent; scope != nil; scope = scope.Parent {
		if found := declarationIn(scope, text); found != nil {
			return found
		}
	}
	return nil
}

func declarationIn(scope *ast.Node, text string) *ast.Node {
	if scope.CanHaveStatements() {
		return declarationInStatements(scope.Statements(), text)
	}
	if found := functionDeclaration(scope, text); found != nil {
		return found
	}
	switch scope.Kind {
	case ast.KindCatchClause:
		return catchDeclaration(scope, text)
	case ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement:
		return loopDeclaration(scope, text)
	}
	return nil
}

func functionDeclaration(scope *ast.Node, text string) *ast.Node {
	switch scope.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression:
		if found := identifierNamed(scope.Name(), text); found != nil {
			return found
		}
	case ast.KindArrowFunction, ast.KindMethodDeclaration, ast.KindConstructor,
		ast.KindGetAccessor, ast.KindSetAccessor:
	default:
		return nil
	}
	for _, param := range scope.Parameters() {
		if found := bindingName(param.Name(), text); found != nil {
			return found
		}
	}
	return nil
}

func catchDeclaration(scope *ast.Node, text string) *ast.Node {
	declaration := scope.AsCatchClause().VariableDeclaration
	if declaration == nil {
		return nil
	}
	return bindingName(declaration.Name(), text)
}

func loopDeclaration(scope *ast.Node, text string) *ast.Node {
	init := scope.Initializer()
	if init == nil || init.Kind != ast.KindVariableDeclarationList {
		return nil
	}
	list := init.AsVariableDeclarationList()
	return declarationsNamed(list.Declarations.Nodes, text)
}

func declarationInStatements(statements []*ast.Node, text string) *ast.Node {
	for _, stmt := range statements {
		if found := statementDeclaration(stmt, text); found != nil {
			return found
		}
	}
	return nil
}

func statementDeclaration(stmt *ast.Node, text string) *ast.Node {
	switch stmt.Kind {
	case ast.KindVariableStatement:
		list := stmt.AsVariableStatement().DeclarationList.AsVariableDeclarationList()
		return declarationsNamed(list.Declarations.Nodes, text)
	case ast.KindFunctionDeclaration, ast.KindClassDeclaration, ast.KindEnumDeclaration:
		return identifierNamed(stmt.Name(), text)
	}
	return nil
}

func declarationsNamed(declarations []*ast.Node, text string) *ast.Node {
	for _, declaration := range declarations {
		if declaration.Kind != ast.KindVariableDeclaration {
			continue
		}
		if found := bindingName(declaration.Name(), text); found != nil {
			return found
		}
	}
	return nil
}

func bindingName(name *ast.Node, text string) *ast.Node {
	if name == nil {
		return nil
	}
	switch name.Kind {
	case ast.KindIdentifier:
		return identifierNamed(name, text)
	case ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
		for _, element := range name.Elements() {
			if element.Kind != ast.KindBindingElement {
				continue
			}
			if found := bindingName(element.Name(), text); found != nil {
				return found
			}
		}
	}
	return nil
}

func identifierNamed(name *ast.Node, text string) *ast.Node {
	if name == nil || name.Kind != ast.KindIdentifier || name.Text() != text {
		return nil
	}
	return name
}

func chosenByCode(declaration *ast.Node) bool {
	variable := ownerVariable(declaration)
	if variable == nil {
		return false
	}
	init := variable.Initializer()
	for init != nil && isWrapper(init.Kind) {
		init = init.Expression()
	}
	if init == nil {
		return false
	}
	switch init.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression, ast.KindClassExpression:
		return true
	}
	return false
}

func isWrapper(kind ast.Kind) bool {
	switch kind {
	case ast.KindParenthesizedExpression, ast.KindAsExpression, ast.KindSatisfiesExpression,
		ast.KindNonNullExpression, ast.KindTypeAssertionExpression:
		return true
	}
	return false
}

func ownerVariable(declaration *ast.Node) *ast.Node {
	for current := declaration.Parent; current != nil; current = current.Parent {
		switch current.Kind {
		case ast.KindBindingElement, ast.KindObjectBindingPattern, ast.KindArrayBindingPattern:
			continue
		case ast.KindVariableDeclaration:
			return current
		default:
			return nil
		}
	}
	return nil
}

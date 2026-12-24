package jsrules

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

type warningReader struct {
	module        *jsModule
	warning, code string
}

func (module *jsModule) warningReader(function *ast.Node) (warningReader, *ast.Node) {
	reader := warningReader{module: module}
	if function == nil {
		return reader, nil
	}
	switch function.Kind {
	case ast.KindArrowFunction, ast.KindFunctionExpression,
		ast.KindFunctionDeclaration, ast.KindMethodDeclaration:
	default:
		return reader, nil
	}
	parameters := function.Parameters()
	if len(parameters) == 0 {
		return reader, nil
	}
	reader.bindWarning(parameters[0].Name())
	return reader, function.Body()
}

func (reader *warningReader) bindWarning(name *ast.Node) {
	if name.Kind == ast.KindIdentifier {
		reader.warning = name.Text()
		return
	}
	if name.Kind != ast.KindObjectBindingPattern {
		return
	}
	for _, element := range name.Elements() {
		binding := element.AsBindingElement()
		key := binding.PropertyName
		if key == nil {
			key = element.Name()
		}
		if text, _ := literalText(key); text == "code" {
			reader.code, _ = literalText(element.Name())
		}
	}
}

func (module *jsModule) filterDrops(function *ast.Node) codeSet {
	reader, body := module.warningReader(function)
	if body == nil {
		return noCodes
	}
	if body.Kind != ast.KindBlock {
		return reader.falsifies(body)
	}
	dropped := codeSet(noCodes)
	for _, statement := range body.Statements() {
		if test, result, isGuard := guard(statement); isGuard {
			// A guard that keeps the warning ends what the later statements can prove.
			if result == nil || result.Kind != ast.KindFalseKeyword {
				return dropped
			}
			dropped = union(dropped, reader.matches(test))
			continue
		}
		if statement.Kind == ast.KindReturnStatement && statement.Expression() != nil {
			dropped = union(dropped, reader.falsifies(statement.Expression()))
		}
		return dropped
	}
	return dropped
}

func guard(statement *ast.Node) (test, result *ast.Node, isGuard bool) {
	if statement.Kind != ast.KindIfStatement {
		return nil, nil, false
	}
	branch := statement.AsIfStatement()
	then := branch.ThenStatement
	if then.Kind == ast.KindBlock && len(then.Statements()) == 1 {
		then = then.Statements()[0]
	}
	if branch.ElseStatement != nil || then.Kind != ast.KindReturnStatement {
		return nil, nil, false
	}
	return branch.Expression, then.Expression(), true
}

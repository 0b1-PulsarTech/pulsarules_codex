package pyfacts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

const (
	kindFunction    = "function_definition"
	kindLambda      = "lambda"
	kindClass       = "class_definition"
	kindDecorated   = "decorated_definition"
	kindDecorator   = "decorator"
	kindBlock       = "block"
	kindIf          = "if_statement"
	kindElif        = "elif_clause"
	kindElse        = "else_clause"
	kindWith        = "with_statement"
	kindTry         = "try_statement"
	kindFinally     = "finally_clause"
	kindMatch       = "match_statement"
	kindReturn      = "return_statement"
	kindRaise       = "raise_statement"
	kindContinue    = "continue_statement"
	kindBreak       = "break_statement"
	kindInteger     = "integer"
	kindFloat       = "float"
	kindType        = "type"
	kindFor         = "for_statement"
	kindWhile       = "while_statement"
	kindExcept      = "except_clause"
	kindCase        = "case_clause"
	kindTernary     = "conditional_expression"
	kindBoolOp      = "boolean_operator"
	kindForIn       = "for_in_clause"
	kindIfClause    = "if_clause"
	kindAssignment  = "assignment"
	kindIdentifier  = "identifier"
	kindSplatList   = "list_splat_pattern"
	kindSplatDict   = "dictionary_splat_pattern"
	kindKeywordSep  = "keyword_separator"
	kindTyped       = "typed_parameter"
	kindDefault     = "default_parameter"
	kindTypedDef    = "typed_default_parameter"
	kindCasePattern = "case_pattern"
	kindCall        = "call"
)

const (
	fieldBody   = "body"
	fieldName   = "name"
	fieldParams = "parameters"
	fieldLeft   = "left"
	fieldRight  = "right"
	fieldType   = "type"

	fieldFunction = "function"
)

func kinds() []string {
	return []string{
		kindFunction,
		kindLambda,
		kindClass,
		kindDecorated,
		kindDecorator,
		kindBlock,
		kindIf,
		kindElif,
		kindElse,
		kindWith,
		kindTry,
		kindFinally,
		kindMatch,
		kindReturn,
		kindRaise,
		kindContinue,
		kindBreak,
		kindInteger,
		kindFloat,
		kindType,
		kindFor,
		kindWhile,
		kindExcept,
		kindCase,
		kindTernary,
		kindBoolOp,
		kindForIn,
		kindIfClause,
		kindAssignment,
		kindIdentifier,
		kindSplatList,
		kindSplatDict,
		kindKeywordSep,
		kindTyped,
		kindDefault,
		kindTypedDef,
		kindCasePattern,
		kindCall,
	}
}

func fields() []string {
	return []string{
		fieldBody, fieldName, fieldParams, fieldLeft, fieldRight, fieldType, fieldFunction,
	}
}

func (run *collector) isCoroutine(node, body *ts.Node) bool {
	head := node.Child(0)
	if head == nil || run.kindOf(head) != "async" || run.yields(body) {
		return false
	}
	// Any other decorator may replace the coroutine with something that is not awaited.
	return !slices.ContainsFunc(run.decorators(node), func(text string) bool {
		name := text[strings.LastIndex(text, ".")+1:]
		return !slices.Contains(
			[]string{"staticmethod", "classmethod", "abstractmethod", "override", "final"}, name,
		)
	})
}

func (run *collector) yields(node *ts.Node) bool {
	switch run.kindOf(node) {
	case "yield":
		return true
	case kindFunction, kindLambda:
		return false
	}
	for idx := range node.NamedChildCount() {
		if run.yields(node.NamedChild(idx)) {
			return true
		}
	}
	return false
}

func (run *collector) memberClass(node *ts.Node) string {
	if !run.inClass(node) {
		return ""
	}
	owner := node.Parent()
	for owner != nil && run.kindOf(owner) != kindClass {
		owner = owner.Parent()
	}
	return run.text(run.field(owner, fieldName))
}

func (run *collector) isModuleLevel(node *ts.Node) bool {
	parent := node.Parent()
	if parent != nil && run.kindOf(parent) == kindDecorated {
		parent = parent.Parent()
	}
	return parent != nil && run.kindOf(parent) == "module"
}

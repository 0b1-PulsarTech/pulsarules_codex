package pyfacts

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

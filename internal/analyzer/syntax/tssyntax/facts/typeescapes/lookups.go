package typeescapes

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
)

func (run *scan) indexLookup(binary *ast.BinaryExpression) (subject string, found, ok bool) {
	call := ast.SkipParentheses(binary.Left)
	if call.Kind != ast.KindCallExpression || calleeName(call) != "indexOf" {
		return "", false, false
	}
	args := call.AsCallExpression().Arguments.Nodes
	if len(args) != 1 {
		return "", false, false
	}
	found, ok = lookupVerdict(
		binary.OperatorToken.Kind,
		strings.ReplaceAll(run.slice(binary.Right), " ", ""),
	)
	return run.slice(args[0]), found, ok
}

func lookupVerdict(operator ast.Kind, bound string) (found, ok bool) {
	switch operator {
	case ast.KindExclamationEqualsEqualsToken,
		ast.KindExclamationEqualsToken,
		ast.KindGreaterThanToken:
		return true, bound == "-1"
	case ast.KindGreaterThanEqualsToken:
		return true, bound == "0"
	case ast.KindEqualsEqualsEqualsToken, ast.KindEqualsEqualsToken:
		return false, bound == "-1"
	case ast.KindLessThanToken:
		return false, bound == "0"
	}
	return false, false
}

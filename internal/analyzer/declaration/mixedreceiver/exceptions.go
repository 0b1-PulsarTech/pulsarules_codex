package mixedreceiver

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type exception struct{ name, signature string }

func parseExceptions(entries []string) []exception {
	rules := make([]exception, 0, len(entries))
	for _, entry := range entries {
		if rule, ok := parseException(entry); ok {
			rules = append(rules, rule)
		}
	}
	return rules
}

func invalidExceptions(entries []string) []string {
	var problems []string
	for _, entry := range entries {
		if _, ok := parseException(entry); !ok {
			problems = append(problems, fmt.Sprintf("invalid except entry %q", entry))
		}
	}
	return problems
}

func parseException(entry string) (exception, bool) {
	name, signature := entry, ""
	if open := strings.Index(entry, "("); open >= 0 {
		name, signature = entry[:open], entry[open:]
	}
	if !token.IsIdentifier(strings.TrimSuffix(strings.TrimPrefix(name, "*"), "*")) {
		return exception{}, false
	}
	if signature == "" {
		return exception{name: name}, true
	}
	expr, err := parser.ParseExpr("func" + signature)
	funcType, isFunc := expr.(*ast.FuncType)
	if err != nil || !isFunc || hasNames(funcType.Params) || hasNames(funcType.Results) {
		return exception{}, false
	}
	return exception{name: name, signature: spelledAny(types.ExprString(funcType))}, true
}

func hasNames(list *ast.FieldList) bool {
	if list == nil {
		return false
	}
	for _, field := range list.List {
		if len(field.Names) > 0 {
			return true
		}
	}
	return false
}

func (rule exception) matches(fn syntax.Function) bool {
	core, isSuffix := strings.CutPrefix(rule.name, "*")
	core, isPrefix := strings.CutSuffix(core, "*")
	var named bool
	switch {
	case isSuffix && isPrefix:
		named = strings.Contains(fn.Name, core)
	case isSuffix:
		named = strings.HasSuffix(fn.Name, core)
	case isPrefix:
		named = strings.HasPrefix(fn.Name, core)
	default:
		named = fn.Name == core
	}
	return named && (rule.signature == "" || rule.signature == spelledAny(signatureOf(fn)))
}

func spelledAny(signature string) string {
	return strings.ReplaceAll(signature, "interface{}", "any")
}

func signatureOf(fn syntax.Function) string {
	params := make([]string, 0, len(fn.ParamTypes))
	for _, param := range fn.ParamTypes {
		params = append(params, param.Type)
	}
	results := make([]string, 0, len(fn.Results))
	for _, result := range fn.Results {
		results = append(results, result.Type)
	}
	text := "func(" + strings.Join(params, ", ") + ")"
	switch len(results) {
	case 0:
		return text
	case 1:
		return text + " " + results[0]
	default:
		return text + " (" + strings.Join(results, ", ") + ")"
	}
}

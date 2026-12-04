package signatures

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) quotedExpression(returned *ts.Node) (*scan, *ts.Node, bool) {
	node := returned
	for node.Type(run.lang) == "type" && node.NamedChildCount() == 1 {
		node = node.NamedChild(0)
	}
	if node.Type(run.lang) != "string" {
		return nil, nil, false
	}
	body, ok := plainBody(node.Text(run.source))
	if !ok {
		return nil, nil, false
	}
	inner := []byte(body)
	tree, err := ts.NewParser(run.lang).ParseStrict(inner)
	if err != nil {
		return nil, nil, false
	}
	root := tree.RootNode()
	if root.HasError() || root.NamedChildCount() != 1 {
		return nil, nil, false
	}
	expression := root.NamedChild(0)
	if expression.Type(run.lang) == "expression_statement" && expression.NamedChildCount() == 1 {
		expression = expression.NamedChild(0)
	}
	return &scan{lang: run.lang, source: inner}, expression, true
}

func plainBody(literal string) (string, bool) {
	const triple = 3
	quote := literal[:1]
	if quote != `"` && quote != "'" || len(literal) < 2 || !strings.HasSuffix(literal, quote) {
		return "", false
	}
	if strings.HasPrefix(literal, strings.Repeat(quote, triple)) ||
		strings.Contains(literal, `\`) {
		return "", false
	}
	return strings.TrimSpace(literal[1 : len(literal)-1]), true
}

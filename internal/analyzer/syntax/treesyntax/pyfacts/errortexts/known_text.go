package errortexts

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func constantsOf(root *ts.Node, lang *ts.Language, source []byte) map[string]string {
	values := map[string]string{}
	for idx := range root.NamedChildCount() {
		stmt := root.NamedChild(idx)
		if stmt.Type(lang) == "expression_statement" && stmt.NamedChildCount() == 1 {
			stmt = stmt.NamedChild(0)
		}
		if stmt.Type(lang) != kindAssignment {
			continue
		}
		left := stmt.ChildByFieldName("left", lang)
		right := stmt.ChildByFieldName("right", lang)
		if left == nil || left.Type(lang) != kindIdentifier || right == nil {
			continue
		}
		name := left.Text(source)
		if !isScreaming(name) {
			continue
		}
		if text, ok := stringLiteral(right, lang, source); ok {
			if _, seen := values[name]; !seen {
				values[name] = text
			}
		}
	}
	return values
}

func isScreaming(name string) bool {
	trimmed := strings.TrimLeft(name, "_")
	return trimmed != "" && strings.ToUpper(trimmed) == trimmed &&
		strings.ToLower(trimmed) != trimmed
}

func stringLiteral(node *ts.Node, lang *ts.Language, source []byte) (string, bool) {
	if node == nil || node.Type(lang) != "string" {
		return "", false
	}
	text := node.Text(source)
	body := strings.TrimLeft(text, "rRbBuUfF")
	if strings.ContainsAny(text[:len(text)-len(body)], "fF") {
		return "", false
	}
	for _, quote := range []string{`"""`, `'''`, `"`, `'`} {
		if inner, found := strings.CutPrefix(body, quote); found {
			return strings.CutSuffix(inner, quote)
		}
	}
	return "", false
}

func (run *scan) knownText(node *ts.Node) (string, bool) {
	node = run.unparen(node)
	if node == nil {
		return "", false
	}
	if text, ok := stringLiteral(node, run.lang, run.source); ok {
		return text, true
	}
	if node.Type(run.lang) == kindIdentifier {
		text, found := run.constants[run.text(node)]
		return text, found
	}
	return "", false
}

package signatures

import (
	ts "github.com/odvcencio/gotreesitter"
)

func Quoted(
	lang *ts.Language, source []byte, node *ts.Node,
) (inner []byte, expression *ts.Node, ok bool) {
	run := &scan{lang: lang, source: source}
	reader, parsed, found := run.quotedExpression(node)
	if !found {
		return nil, nil, false
	}
	return reader.source, parsed, true
}

func Subscript(
	lang *ts.Language, source []byte, node *ts.Node,
) (head string, elements []*ts.Node, ok bool) {
	kind := node.Type(lang)
	if (kind != "generic_type" && kind != "subscript") || node.NamedChildCount() < 2 {
		return "", nil, false
	}
	run := &scan{lang: lang, source: source}
	head, elements = run.splitSubscript(kind, node)
	return head, elements, true
}

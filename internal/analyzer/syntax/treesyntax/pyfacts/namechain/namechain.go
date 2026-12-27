package namechain

import ts "github.com/odvcencio/gotreesitter"

func Of(node *ts.Node, lang *ts.Language, source []byte) ([]string, bool) {
	const (
		kindIdent     = "identifier"
		kindAttribute = "attribute"
		fieldObject   = "object"
		fieldAttr     = "attribute"
	)
	if node == nil {
		return nil, false
	}
	switch node.Type(lang) {
	case kindIdent:
		return []string{text(node, source)}, true
	case kindAttribute:
		base, ok := Of(node.ChildByFieldName(fieldObject, lang), lang, source)
		if !ok {
			return nil, false
		}
		return append(base, text(node.ChildByFieldName(fieldAttr, lang), source)), true
	}
	return nil, false
}

func text(node *ts.Node, source []byte) string {
	if node == nil {
		return ""
	}
	return node.Text(source)
}

package shapes

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

type base struct {
	node    *ts.Node
	name    string
	keyword bool
}

func basesOf(lang *ts.Language, source []byte, class *ts.Node) []base {
	list := class.ChildByFieldName("superclasses", lang)
	if list == nil {
		return nil
	}
	found := make([]base, 0, list.NamedChildCount())
	for _, node := range nodes.Named(list) {
		entry := base{node: node}
		if node.Type(lang) == "keyword_argument" {
			entry.node, entry.keyword = node.ChildByFieldName("value", lang), true
		}
		if entry.node != nil {
			path := parts(entry.node.Text(source))
			entry.name = path[len(path)-1]
			found = append(found, entry)
		}
	}
	return found
}

func (qual *Qualifier) decoratorTexts(class *ts.Node) []string {
	parent := class.Parent()
	if parent == nil || parent.Type(qual.lang) != "decorated_definition" {
		return nil
	}
	var texts []string
	for _, child := range nodes.Named(parent) {
		if child.Type(qual.lang) != "decorator" || child.NamedChildCount() == 0 {
			continue
		}
		expr := child.NamedChild(0)
		if expr.Type(qual.lang) == "call" {
			expr = expr.ChildByFieldName("function", qual.lang)
		}
		texts = append(texts, qual.text(expr))
	}
	return texts
}

func IsInterface(lang *ts.Language, source []byte, class *ts.Node) bool {
	return slices.ContainsFunc(basesOf(lang, source, class), func(item base) bool {
		if item.keyword {
			return item.name == "ABCMeta"
		}
		return item.name == "Protocol" || item.name == "ABC"
	})
}

func IsProtocol(lang *ts.Language, source []byte, class *ts.Node) bool {
	return slices.ContainsFunc(basesOf(lang, source, class), func(item base) bool {
		return !item.keyword && item.name == "Protocol"
	})
}

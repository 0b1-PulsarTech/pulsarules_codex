package rustfacts

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *collector) isTestAttribute(item *ts.Node) bool {
	attribute := item.NamedChild(0)
	if attribute == nil || attribute.NamedChildCount() == 0 {
		return false
	}
	path := run.text(attribute.NamedChild(0))
	name := path[strings.LastIndex(path, ":")+1:]
	var arguments *ts.Node
	if attribute.NamedChildCount() > 1 {
		arguments = attribute.NamedChild(1)
	}
	// A runtime spells its test attribute as a path that ends in the same word.
	if name == "test" {
		return true
	}
	return path == "cfg" && arguments != nil && run.requiresTest(arguments)
}

func (run *collector) requiresTest(list *ts.Node) bool {
	// Only a predicate that holds in test builds alone counts: any and not hold outside them too.
	previous := ""
	for idx := range list.NamedChildCount() {
		item := list.NamedChild(idx)
		if run.kindOf(item) != "token_tree" {
			previous = run.text(item)
			if previous == "test" {
				return true
			}
			continue
		}
		if previous == "all" && run.requiresTest(item) {
			return true
		}
	}
	return false
}

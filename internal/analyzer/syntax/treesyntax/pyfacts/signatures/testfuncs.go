package signatures

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"
)

func (run *scan) isTest(fn *ts.Node, name string) bool {
	if strings.HasPrefix(name, "test") {
		return true
	}
	parent := fn.Parent()
	if parent == nil || parent.Type(run.lang) != "decorated_definition" {
		return false
	}
	for idx := range parent.NamedChildCount() {
		child := parent.NamedChild(idx)
		if child.Type(run.lang) == "decorator" && run.isFixture(child) {
			return true
		}
	}
	return false
}

func (run *scan) isFixture(decorator *ts.Node) bool {
	text := strings.TrimPrefix(strings.TrimSpace(decorator.Text(run.source)), "@")
	callee, _, _ := strings.Cut(text, "(")
	return strings.HasSuffix(strings.TrimSpace(callee), "fixture")
}

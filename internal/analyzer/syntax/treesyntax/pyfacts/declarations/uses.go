package declarations

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"
)

type uses struct {
	run     *scan
	owner   string
	globals []map[string]bool
	traced  map[string][]string
}

func newUses(run *scan) *uses {
	return &uses{run: run, traced: map[string][]string{}}
}

func (found *uses) walk(root *ts.Node) {
	found.visit(root, nil)
	for name, idx := range found.run.private {
		found.run.facts[idx].Owners = found.traced[name]
	}
}

func (found *uses) visit(node, parent *ts.Node) {
	if node.IsError() || node.IsMissing() {
		return
	}
	kind := node.Type(found.run.lang)
	switch kind {
	case "import_statement", "import_from_statement", "future_import_statement":
		return
	case "global_statement":
		found.declareGlobals(node)
	case kindIdentifier:
		if found.isUse(node, parent) {
			found.record(node.Text(found.run.source))
		}
	}
	saved := found.owner
	if label, scoped := found.scopeOf(kind, node); scoped {
		found.owner = label
		found.globals = append(found.globals, map[string]bool{})
		defer func() { found.globals = found.globals[:len(found.globals)-1] }()
	}
	for idx := range node.NamedChildCount() {
		found.visit(node.NamedChild(idx), node)
	}
	found.owner = saved
}

func (found *uses) scopeOf(kind string, node *ts.Node) (string, bool) {
	if kind != "function_definition" {
		return "", false
	}
	return found.run.text(node.ChildByFieldName("name", found.run.lang)), true
}

func (found *uses) declareGlobals(node *ts.Node) {
	if len(found.globals) == 0 {
		return
	}
	for idx := range node.NamedChildCount() {
		found.globals[len(found.globals)-1][node.NamedChild(idx).Text(found.run.source)] = true
	}
}

func (found *uses) record(name string) {
	if _, tracked := found.run.private[name]; !tracked {
		return
	}
	if !slices.Contains(found.traced[name], found.owner) {
		found.traced[name] = append(found.traced[name], found.owner)
	}
}

func (found *uses) isField(parent, node *ts.Node, field string) bool {
	named := parent.ChildByFieldName(field, found.run.lang)
	return named != nil && named.StartByte() == node.StartByte()
}

func (found *uses) isUse(node, parent *ts.Node) bool {
	if parent == nil {
		return true
	}
	switch parent.Type(found.run.lang) {
	case "attribute":
		return !found.isField(parent, node, "attribute")
	case "parameters", "typed_parameter", "lambda_parameters":
		return false
	case "keyword_argument", "function_definition", "class_definition", "default_parameter",
		"typed_default_parameter":
		return !found.isField(parent, node, "name")
	case kindAssignment, "augmented_assignment", "for_statement", "for_in_clause":
		return !found.isLocalBinding(parent, node)
	}
	return true
}

func (found *uses) isLocalBinding(parent, node *ts.Node) bool {
	if !found.isField(parent, node, fieldLeft) {
		return false
	}
	if len(found.globals) == 0 {
		return true
	}
	return !found.globals[len(found.globals)-1][node.Text(found.run.source)]
}

package signatures

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) results(fn *ts.Node) []syntax.Result {
	returned := fn.ChildByFieldName("return_type", run.lang)
	if returned == nil {
		return nil
	}
	reader, expression := run, returned
	if inner, node, ok := run.quotedExpression(returned); ok {
		reader, expression = inner, node
	}
	head, elements := reader.subscriptOf(expression)
	if head != "tuple" && !strings.HasSuffix(head, "Tuple") {
		return nil
	}
	var found []syntax.Result
	for _, element := range elements {
		text := strings.TrimSpace(element.Text(reader.source))
		// A trailing "..." makes the tuple a homogeneous sequence of any length.
		if text == "..." {
			return nil
		}
		found = append(found, syntax.Result{Type: text})
	}
	return found
}

func (run *scan) subscriptOf(node *ts.Node) (head string, elements []*ts.Node) {
	for node != nil {
		kind := node.Type(run.lang)
		if (kind == "generic_type" || kind == "subscript") && node.NamedChildCount() > 1 {
			return run.splitSubscript(kind, node)
		}
		if node.NamedChildCount() == 0 {
			return "", nil
		}
		node = node.NamedChild(0)
	}
	return "", nil
}

func (run *scan) splitSubscript(kind string, node *ts.Node) (head string, elements []*ts.Node) {
	head = node.NamedChild(0).Text(run.source)
	holder, first := node, 1
	if kind == "generic_type" {
		holder, first = node.NamedChild(1), 0
	}
	for idx := first; idx < holder.NamedChildCount(); idx++ {
		elements = append(elements, holder.NamedChild(idx))
	}
	return head, elements
}

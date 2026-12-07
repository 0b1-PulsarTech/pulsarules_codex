package typeflows

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/shapes"
)

const Caps = syntax.CapTypeFlows

type owner struct {
	name     string
	protocol bool
	qual     *shapes.Qualifier
}

type collector struct {
	qual  *shapes.Qualifier
	flows []syntax.TypeFlow
}

func Collect(root *ts.Node, qual *shapes.Qualifier) []syntax.TypeFlow {
	found := &collector{qual: qual}
	found.walk(root, nil)
	return found.flows
}

func (found *collector) walk(node *ts.Node, within *owner) {
	lang := found.qual.Lang()
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		switch child.Type(lang) {
		case "function_definition":
			found.function(child, within)
		case "class_definition":
			found.walk(child, found.classOwner(child, within))
		default:
			found.walk(child, within)
		}
	}
}

func (found *collector) classOwner(class *ts.Node, outer *owner) *owner {
	qual := found.qual
	if outer != nil {
		qual = outer.qual
	}
	lang := found.qual.Lang()
	return &owner{
		name:     found.qual.Text(class.ChildByFieldName("name", lang)),
		protocol: found.qual.IsProtocol(class),
		qual:     qual.Scoped(found.typeParams(class)...),
	}
}

func (found *collector) typeParams(node *ts.Node) []string {
	lang := found.qual.Lang()
	var names []string
	for idx := range node.NamedChildCount() {
		list := node.NamedChild(idx)
		if list.Type(lang) != "type_parameter" {
			continue
		}
		for item := range list.NamedChildCount() {
			names = append(names, found.qual.Text(list.NamedChild(item)))
		}
	}
	return names
}

func (found *collector) function(def *ts.Node, within *owner) {
	lang := found.qual.Lang()
	qual := found.qual
	if within != nil {
		qual = within.qual
	}
	qual = qual.Scoped(found.typeParams(def)...)
	marks := found.decorationsOf(def)
	port := within != nil && (within.protocol || marks.abstract)
	flow := syntax.TypeFlow{
		Func: found.qual.Text(def.ChildByFieldName("name", lang)),
		Line: int(def.StartPoint().Row) + 1, Port: port,
		Outputs: qual.Refs(def.ChildByFieldName("return_type", lang)),
	}
	hasReceiver, skip := within != nil && !marks.static, 0
	if hasReceiver {
		skip = 1
	}
	flow.Inputs = found.inputs(qual, def, skip)
	if within != nil {
		flow.Func = within.name + "." + flow.Func
		if hasReceiver && !marks.class && !port {
			flow.Inputs = prepend(flow.Inputs, qual.Self(within.name))
		}
	}
	if !port {
		flow.Builds = found.builds(qual, def.ChildByFieldName("body", lang), selfOf(within, marks))
	}
	found.flows = append(found.flows, flow)
}

func selfOf(within *owner, marks decorated) string {
	if within != nil && marks.class {
		return within.name
	}
	return ""
}

func prepend(refs []syntax.TypeRef, first syntax.TypeRef) []syntax.TypeRef {
	return append([]syntax.TypeRef{first}, slices.DeleteFunc(refs, func(ref syntax.TypeRef) bool {
		return ref == first
	})...)
}

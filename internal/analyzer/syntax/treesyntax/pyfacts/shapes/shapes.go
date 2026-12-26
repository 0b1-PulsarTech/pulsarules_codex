package shapes

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

const Caps = syntax.CapShapes

type class struct {
	node      *ts.Node
	name      string
	framework framework
	extra     []syntax.ShapeField
}

func Collect(root *ts.Node, qual *Qualifier) []syntax.Shape {
	var classes []*class
	qual.eachClass(root, func(node *ts.Node) {
		item := &class{node: node, name: qual.text(node.ChildByFieldName("name", qual.lang))}
		item.framework = qual.frameworkOf(node)
		item.extra = qual.initFields(node)
		classes = append(classes, item)
	})
	index := make(map[string]*class, len(classes))
	for _, item := range classes {
		index[item.name] = item
	}
	var found []syntax.Shape
	for _, item := range classes {
		if shape, ok := qual.build(item, index, map[string]bool{}); ok {
			found = append(found, shape)
		}
	}
	return found
}

func (qual *Qualifier) eachClass(node *ts.Node, visit func(*ts.Node)) {
	if node.Type(qual.lang) == "class_definition" {
		visit(node)
	}
	for _, child := range nodes.Named(node) {
		qual.eachClass(child, visit)
	}
}

func (qual *Qualifier) inherits(
	item *class,
	index map[string]*class,
	seen map[string]bool,
) framework {
	found := item.framework
	if seen[item.name] {
		return found
	}
	seen[item.name] = true
	for _, parent := range qual.localBases(item, index) {
		found = merge(found, qual.inherits(parent, index, seen))
	}
	return found
}

func (qual *Qualifier) localBases(item *class, index map[string]*class) []*class {
	var found []*class
	for _, entry := range basesOf(qual.lang, qual.source, item.node) {
		path := parts(entry.node.Text(qual.source))
		if parent, ok := index[path[len(path)-1]]; ok && !entry.keyword && len(path) == 1 {
			found = append(found, parent)
		}
	}
	return found
}

func (qual *Qualifier) build(
	item *class, index map[string]*class, seen map[string]bool,
) (syntax.Shape, bool) {
	marks := qual.inherits(item, index, seen)
	if !marks.shape && len(item.extra) == 0 {
		return syntax.Shape{}, false
	}
	shape := syntax.Shape{
		Name: item.name, Line: int(item.node.StartPoint().Row) + 1,
		EndLine: endLine(item.node), Kind: syntax.ShapeClass, Wire: marks.wire,
	}
	shape.Fields = append(shape.Fields, qual.embeddedFields(item, index)...)
	shape.Fields = append(shape.Fields, qual.classFields(item.node)...)
	for _, field := range item.extra {
		if !hasField(shape.Fields, field.Name) {
			shape.Fields = append(shape.Fields, field)
		}
	}
	return shape, true
}

func endLine(node *ts.Node) int {
	end := node.EndPoint()
	row := int(end.Row) + 1
	if end.Column == 0 && row > int(node.StartPoint().Row)+1 {
		row--
	}
	return row
}

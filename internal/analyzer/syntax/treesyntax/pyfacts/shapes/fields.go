package shapes

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/signatures"
)

func hasField(fields []syntax.ShapeField, name string) bool {
	return slices.ContainsFunc(
		fields,
		func(field syntax.ShapeField) bool { return field.Name == name },
	)
}

func (qual *Qualifier) embeddedFields(item *class, index map[string]*class) []syntax.ShapeField {
	var found []syntax.ShapeField
	for _, parent := range qual.localBases(item, index) {
		if _, isShape := qual.build(parent, index, map[string]bool{}); !isShape {
			continue
		}
		for _, entry := range basesOf(qual.lang, qual.source, item.node) {
			if entry.keyword || entry.name != parent.name {
				continue
			}
			found = append(found, syntax.ShapeField{
				Name: parent.name, Type: qual.text(entry.node),
				Line: int(entry.node.StartPoint().Row) + 1, Embedded: true,
				Kind: syntax.KindNamed, Refs: qual.Refs(entry.node),
			})
		}
	}
	return found
}

func (qual *Qualifier) classFields(class *ts.Node) []syntax.ShapeField {
	body := class.ChildByFieldName("body", qual.lang)
	if body == nil {
		return nil
	}
	var found []syntax.ShapeField
	for _, stmt := range nodes.Named(body) {
		if stmt.Type(qual.lang) == "expression_statement" && stmt.NamedChildCount() == 1 {
			stmt = stmt.NamedChild(0)
		}
		target := stmt.ChildByFieldName("left", qual.lang)
		kind := stmt.ChildByFieldName("type", qual.lang)
		if stmt.Type(qual.lang) != "assignment" || kind == nil ||
			target == nil || target.Type(qual.lang) != "identifier" || qual.isMarker(kind) {
			continue
		}
		found = append(found, qual.field(qual.text(target), kind, stmt))
	}
	return found
}

func (qual *Qualifier) isMarker(annotation *ts.Node) bool {
	switch lastSegment(parts(qual.text(annotation))[0]) {
	case "ClassVar", "KW_ONLY":
		return true
	}
	return false
}

func (qual *Qualifier) field(name string, annotation, at *ts.Node) syntax.ShapeField {
	text := qual.annotationText(annotation)
	return syntax.ShapeField{
		Name: name, Type: text, Line: int(at.StartPoint().Row) + 1, Bool: text == "bool",
		Kind: qual.Kind(annotation), Refs: qual.Refs(annotation),
	}
}

func (qual *Qualifier) annotationText(annotation *ts.Node) string {
	node := qual.unwrap(annotation)
	if node.Type(qual.lang) == "string" {
		if inner, _, ok := signatures.Quoted(qual.lang, qual.source, node); ok {
			return string(inner)
		}
	}
	joined := strings.Join(strings.Fields(qual.text(node)), " ")
	return strings.NewReplacer("[ ", "[", " ]", "]", "( ", "(", " )", ")").Replace(joined)
}

func (qual *Qualifier) initFields(class *ts.Node) []syntax.ShapeField {
	body := class.ChildByFieldName("body", qual.lang)
	if body == nil {
		return nil
	}
	var found []syntax.ShapeField
	for _, stmt := range nodes.Named(body) {
		if stmt.Type(qual.lang) == "decorated_definition" {
			stmt = stmt.ChildByFieldName("definition", qual.lang)
		}
		if stmt != nil && stmt.Type(qual.lang) == "function_definition" &&
			qual.text(stmt.ChildByFieldName("name", qual.lang)) == "__init__" {
			found = qual.selfAnnotations(found, stmt)
		}
	}
	return found
}

func (qual *Qualifier) selfAnnotations(found []syntax.ShapeField, fn *ts.Node) []syntax.ShapeField {
	params := fn.ChildByFieldName("parameters", qual.lang)
	if params == nil || params.NamedChildCount() == 0 {
		return found
	}
	self := qual.text(params.NamedChild(0))
	var walk func(*ts.Node)
	walk = func(node *ts.Node) {
		target := node.ChildByFieldName("left", qual.lang)
		kind := node.ChildByFieldName("type", qual.lang)
		if node.Type(qual.lang) == "assignment" && kind != nil && target != nil &&
			target.Type(qual.lang) == "attribute" &&
			qual.text(target.ChildByFieldName("object", qual.lang)) == self {
			name := qual.text(target.ChildByFieldName("attribute", qual.lang))
			if !hasField(found, name) {
				found = append(found, qual.field(name, kind, node))
			}
		}
		for _, child := range nodes.Named(node) {
			walk(child)
		}
	}
	walk(fn.ChildByFieldName("body", qual.lang))
	return found
}

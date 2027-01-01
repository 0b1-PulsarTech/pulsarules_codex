package twins

import (
	"slices"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/treesyntax/pyfacts/nodes"
)

func (run *scan) statements(list []*ts.Node) ([]syntax.Part, bool) {
	parts := make([]syntax.Part, 0, len(list))
	for _, stmt := range list {
		if stmt.Type(run.lang) == "expression_statement" && stmt.NamedChildCount() == 1 {
			stmt = stmt.NamedChild(0)
		}
		part := run.expr(stmt)
		switch {
		case part.Kind == syntax.PartAssign, part.Kind == syntax.PartCall:
		case part.Kind == syntax.PartWrap && part.Name == "await":
		default:
			return nil, false
		}
		parts = append(parts, part)
	}
	return parts, true
}

func (run *scan) fields(node *ts.Node, names ...string) []syntax.Part {
	parts := make([]syntax.Part, 0, len(names))
	for _, name := range names {
		parts = append(parts, run.expr(node.ChildByFieldName(name, run.lang)))
	}
	return parts
}

func (run *scan) expr(node *ts.Node) syntax.Part {
	if node == nil {
		return syntax.Part{Kind: syntax.PartOther}
	}
	kind := node.Type(run.lang)
	if kind == "parenthesized_expression" && node.NamedChildCount() == 1 {
		return run.expr(node.NamedChild(0))
	}
	part := syntax.Part{Kind: leafKind(kind), Text: run.text(node)}
	switch kind {
	case "string":
		// An f-string runs and reads what is written inside it.
		if slices.ContainsFunc(nodes.Named(node), run.isInterpolation) {
			part.Kind = syntax.PartOther
		}
	case "attribute", "subscript", "call":
		return run.access(part, node)
	case "assignment", "augmented_assignment", "named_expression":
		return run.binding(part, node)
	case "binary_operator", "boolean_operator", "comparison_operator", "not_operator",
		"keyword_argument", "await":
		return run.operator(part, node)
	}
	return part
}

func (run *scan) isInterpolation(node *ts.Node) bool {
	return node.Type(run.lang) == "interpolation"
}

func leafKind(kind string) syntax.PartKind {
	switch kind {
	case "identifier":
		return syntax.PartName
	case "string", "integer", "float", "true", "false", "none":
		return syntax.PartLiteral
	case "lambda", "yield", "expression_list", "list_splat", "dictionary_splat",
		"slice":
		return syntax.PartFixed
	case "conditional_expression":
		return syntax.PartChoice
	default:
		return syntax.PartOther
	}
}

func (run *scan) access(part syntax.Part, node *ts.Node) syntax.Part {
	switch node.Type(run.lang) {
	case "attribute":
		part.Kind = syntax.PartMember
		part.Name = run.text(node.ChildByFieldName("attribute", run.lang))
		part.Parts = run.fields(node, "object")
	case "subscript":
		if node.NamedChildCount() > 2 {
			return part
		}
		part.Kind, part.Parts = syntax.PartIndex, run.fields(node, "value", "subscript")
	default:
		part.Kind, part.Parts = syntax.PartCall, run.fields(node, "function")
		part.Parts = append(part.Parts, run.arguments(node)...)
	}
	return part
}

func (run *scan) binding(part syntax.Part, node *ts.Node) syntax.Part {
	switch node.Type(run.lang) {
	case "named_expression":
		part.Kind = syntax.PartAssign
		part.Parts = run.fields(node, "name", "value")
	case "augmented_assignment":
		part.Kind = syntax.PartAssign
		part.Name = run.text(node.ChildByFieldName("operator", run.lang))
		part.Parts = run.fields(node, "left", "right")
	default:
		// An annotated or chained assignment has no conditional form that keeps its meaning.
		right := node.ChildByFieldName("right", run.lang)
		if node.ChildByFieldName("type", run.lang) != nil || right == nil ||
			right.Type(run.lang) == "assignment" {
			return part
		}
		part.Kind, part.Name = syntax.PartAssign, "="
		part.Parts = run.fields(node, "left", "right")
	}
	return part
}

func (run *scan) operator(part syntax.Part, node *ts.Node) syntax.Part {
	part.Kind = syntax.PartWrap
	switch node.Type(run.lang) {
	case "keyword_argument":
		part.Name = run.text(node.ChildByFieldName("name", run.lang)) + "="
		part.Parts = run.fields(node, "value")
	case "await":
		part.Name = "await"
		if node.NamedChildCount() == 1 {
			part.Parts = []syntax.Part{run.expr(node.NamedChild(0))}
		}
	case "not_operator":
		part.Name, part.Parts = "not", run.fields(node, "argument")
	case "comparison_operator":
		// A chain such as a < b < c has more than two operands and stays opaque.
		if node.NamedChildCount() != 2 {
			part.Kind = syntax.PartOther
			return part
		}
		part.Name = run.text(node.ChildByFieldName("operators", run.lang))
		part.Parts = []syntax.Part{run.expr(node.NamedChild(0)), run.expr(node.NamedChild(1))}
	default:
		part.Name = run.text(node.ChildByFieldName("operator", run.lang))
		part.Parts = run.fields(node, "left", "right")
	}
	return part
}

func (run *scan) arguments(node *ts.Node) []syntax.Part {
	list := node.ChildByFieldName("arguments", run.lang)
	if list == nil {
		return nil
	}
	if list.Type(run.lang) != "argument_list" {
		return []syntax.Part{run.expr(list)}
	}
	var parts []syntax.Part
	for _, child := range nodes.Named(list) {
		if child.Type(run.lang) != "comment" {
			parts = append(parts, run.expr(child))
		}
	}
	return parts
}

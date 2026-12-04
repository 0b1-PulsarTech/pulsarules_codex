package calls

import (
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) field(node *ts.Node) {
	const kindAssignment = "assignment"
	if node.Type(run.lang) != kindAssignment {
		return
	}
	typed := node.ChildByFieldName("type", run.lang)
	left := node.ChildByFieldName("left", run.lang)
	name := run.fieldName(node, left)
	if typed == nil || name == "" {
		return
	}
	run.facts.Fields = append(run.facts.Fields, syntax.Field{
		Name: name,
		Line: run.line(left),
		Type: strings.Join(strings.Fields(run.text(typed)), ""),
	})
}

func (run *scan) fieldName(assignment, left *ts.Node) string {
	if left == nil {
		return ""
	}
	if left.Type(run.lang) == kindAttribute {
		object := run.text(left.ChildByFieldName(fieldObject, run.lang))
		if object != "self" {
			return ""
		}
		return run.text(left.ChildByFieldName(fieldAttr, run.lang))
	}
	if left.Type(run.lang) == kindIdent && run.isClassLevel(assignment) {
		return run.text(left)
	}
	return ""
}

func (run *scan) isClassLevel(assignment *ts.Node) bool {
	const kindClass = "class_definition"
	block := assignment.Parent()
	// The grammar wraps a statement in expression_statement in some versions only.
	if block != nil && block.Type(run.lang) == "expression_statement" {
		block = block.Parent()
	}
	if block == nil {
		return false
	}
	owner := block.Parent()
	return owner != nil && owner.Type(run.lang) == kindClass
}

package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

const Caps syntax.Caps = syntax.CapFingerprint

const (
	kindFunction = "function_definition"
	kindComment  = "comment"
)

type scan struct {
	lang   *ts.Language
	source []byte
}

func Annotate(root *ts.Node, lang *ts.Language, source []byte, funcs []syntax.Function) {
	const (
		fieldBody   = "body"
		fieldName   = "name"
		fieldParams = "parameters"
		fieldReturn = "return_type"
	)
	run := &scan{lang: lang, source: source}
	claimed := make([]bool, len(funcs))
	run.each(root, func(node *ts.Node) {
		body := node.ChildByFieldName(fieldBody, lang)
		if body == nil {
			return
		}
		name := node.ChildByFieldName(fieldName, lang).Text(source)
		line := int(node.StartPoint().Row) + 1
		for idx := range funcs {
			if claimed[idx] || !isPlain(funcs[idx]) || funcs[idx].Line != line ||
				funcs[idx].Name != name {
				continue
			}
			claimed[idx] = true
			funcs[idx].Fingerprint = run.shapeHash(
				node.ChildByFieldName(fieldReturn, lang),
				node.ChildByFieldName(fieldParams, lang),
				body,
			)
			funcs[idx].Statements = run.countBlock(body)
			return
		}
	})
}

func isPlain(fn syntax.Function) bool {
	return fn.Kind == syntax.FuncFunction || fn.Kind == syntax.FuncMethod
}

func (run *scan) each(node *ts.Node, visit func(*ts.Node)) {
	if node.Type(run.lang) == kindFunction {
		visit(node)
	}
	for idx := range node.ChildCount() {
		run.each(node.Child(idx), visit)
	}
}

func (run *scan) shapeHash(roots ...*ts.Node) string {
	var shape strings.Builder
	for _, root := range roots {
		run.describe(&shape, root)
	}
	sum := sha256.Sum256([]byte(shape.String()))
	return hex.EncodeToString(sum[:])
}

func (run *scan) describe(shape *strings.Builder, node *ts.Node) {
	if node == nil {
		return
	}
	kind := node.Type(run.lang)
	if kind == kindComment {
		return
	}
	shape.WriteString("(" + kind)
	if node.ChildCount() == 0 && node.IsNamed() {
		shape.WriteString(" " + node.Text(run.source))
	}
	for idx := range node.ChildCount() {
		run.describe(shape, node.Child(idx))
	}
	shape.WriteString(")")
}

func (run *scan) countBlock(block *ts.Node) int {
	count := 0
	for idx := range block.NamedChildCount() {
		stmt := block.NamedChild(idx)
		if stmt.Type(run.lang) == kindComment {
			continue
		}
		count += 1 + run.nested(stmt)
	}
	return count
}

func (run *scan) nested(node *ts.Node) int {
	const (
		kindClass     = "class_definition"
		kindLambda    = "lambda"
		kindDecorated = "decorated_definition"
		kindBlock     = "block"
	)
	switch node.Type(run.lang) {
	case kindFunction, kindClass, kindLambda, kindDecorated:
		return 0
	}
	count := 0
	for idx := range node.ChildCount() {
		child := node.Child(idx)
		if child.Type(run.lang) == kindBlock {
			count += run.countBlock(child)
			continue
		}
		count += run.nested(child)
	}
	return count
}

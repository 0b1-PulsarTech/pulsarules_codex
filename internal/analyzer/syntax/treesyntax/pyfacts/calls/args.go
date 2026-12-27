package calls

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/duration"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

func (run *scan) args(list *ts.Node) []syntax.Arg {
	const kindComment = "comment"
	var found []syntax.Arg
	for idx := range list.NamedChildCount() {
		child := list.NamedChild(idx)
		if child.Type(run.lang) != kindComment {
			found = append(found, run.arg(child))
		}
	}
	return found
}

func (run *scan) arg(node *ts.Node) syntax.Arg {
	const kindKeyword = "keyword_argument"
	var key string
	if node.Type(run.lang) == kindKeyword {
		key = run.text(node.ChildByFieldName("name", run.lang))
		node = node.ChildByFieldName("value", run.lang)
	}
	built := syntax.Arg{Text: run.text(node), Key: key, Idents: run.names(node)}
	built.Bool = node.Type(run.lang) == "true" || node.Type(run.lang) == "false"
	if node.Type(run.lang) == kindIdent {
		built.Ident = built.Text
	}
	built.Str, built.HasStr = run.stringLiteral(node)
	built.Lead, built.Trail, built.IsText = run.textFacts(node)
	built.Interpolated = run.isInterpolated(node)
	built.Strs = run.stringElements(node)
	if kind := node.Type(run.lang); kind == "integer" || kind == "float" {
		measure := duration.Scalar(language.Python, built.Text)
		built.Millis, built.HasMillis = measure.Millis, measure.HasMillis
	}
	built.Int, built.HasInt = run.intLiteral(node)
	if node.Type(run.lang) == kindCall && !run.isConversion(node) {
		built.Inner = []syntax.Call{run.call(node)}
	}
	return built
}

func (run *scan) stringElements(node *ts.Node) []string {
	const kindList = "list"
	if node.Type(run.lang) != kindList {
		return nil
	}
	var found []string
	for idx := range node.NamedChildCount() {
		if text, isString := run.stringLiteral(node.NamedChild(idx)); isString {
			found = append(found, text)
		}
	}
	return found
}

func (run *scan) names(node *ts.Node) []string {
	const (
		kindParen    = "parenthesized_expression"
		kindUnary    = "unary_operator"
		kindSubs     = "subscript"
		kindBinary   = "binary_operator"
		kindBoolean  = "boolean_operator"
		kindString   = "string"
		kindConcat   = "concatenated_string"
		fieldValue   = "value"
		fieldArgNode = "argument"
	)
	if node == nil {
		return nil
	}
	switch node.Type(run.lang) {
	case kindIdent:
		if _, imported := run.bound[run.text(node)]; !imported {
			return []string{run.text(node)}
		}
	case kindAttribute:
		return []string{run.text(node.ChildByFieldName(fieldAttr, run.lang))}
	case kindParen:
		return run.names(node.NamedChild(0))
	case kindUnary:
		return run.names(node.ChildByFieldName(fieldArgNode, run.lang))
	case kindSubs:
		return run.names(node.ChildByFieldName(fieldValue, run.lang))
	case kindBinary, kindBoolean:
		return append(
			run.names(node.ChildByFieldName("left", run.lang)),
			run.names(node.ChildByFieldName("right", run.lang))...,
		)
	case kindString, kindConcat:
		return run.interpolated(node)
	case kindCall:
		return run.conversionNames(node)
	}
	return nil
}

func (run *scan) interpolated(node *ts.Node) []string {
	const kindInterpolation = "interpolation"
	var names []string
	for idx := range node.NamedChildCount() {
		child := node.NamedChild(idx)
		switch child.Type(run.lang) {
		case kindInterpolation:
			names = append(names, run.names(child.ChildByFieldName("expression", run.lang))...)
		case "string":
			names = append(names, run.interpolated(child)...)
		}
	}
	return names
}

func (run *scan) isConversion(call *ts.Node) bool {
	fun := call.ChildByFieldName(fieldFunction, run.lang)
	if fun == nil || fun.Type(run.lang) != kindIdent {
		return false
	}
	switch run.text(fun) {
	case "str", "bytes", "repr":
		return true
	}
	return false
}

func (run *scan) conversionNames(call *ts.Node) []string {
	if !run.isConversion(call) {
		return nil
	}
	var names []string
	if args := call.ChildByFieldName(fieldArgs, run.lang); args != nil {
		for idx := range args.NamedChildCount() {
			names = append(names, run.names(args.NamedChild(idx))...)
		}
	}
	return names
}

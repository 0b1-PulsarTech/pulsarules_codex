package pyfacts

import (
	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type param struct {
	name, typeName                                 string
	line                                           int
	isBool, isAfterStar, isSplat, isKwargs, isRecv bool
}

func (run *collector) parameters(fn *ts.Node, who identity) []param {
	list := run.field(fn, fieldParams)
	if list == nil {
		return nil
	}
	var params []param
	isAfterStar := false
	for idx := range list.NamedChildCount() {
		child := list.NamedChild(idx)
		kind := run.kindOf(child)
		if kind == kindKeywordSep {
			isAfterStar = true
			continue
		}
		item, ok := run.describe(kind, child)
		if !ok {
			continue
		}
		item.isAfterStar = isAfterStar && !item.isSplat
		isAfterStar = isAfterStar || (item.isSplat && !item.isKwargs)
		item.isRecv = who.skipsReceiver && len(params) == 0 &&
			(item.name == "self" || item.name == "cls")
		params = append(params, item)
	}
	return params
}

func (run *collector) describe(kind string, node *ts.Node) (param, bool) {
	item := param{line: run.line(node)}
	switch kind {
	case kindIdentifier:
		item.name = run.text(node)
	case kindDefault:
		item.name = run.text(run.field(node, fieldName))
	case kindTypedDef:
		item.name = run.text(run.field(node, fieldName))
		item.isBool = run.text(run.field(node, fieldType)) == "bool"
		item.typeName = typeNameOf(run.text(run.field(node, fieldType)))
	case kindTyped:
		item.name = run.nameOf(node.NamedChild(0))
		inner := run.kindOf(node.NamedChild(0))
		item.isSplat, item.isKwargs = run.isSplat(inner), inner == kindSplatDict
		item.isBool = run.text(run.field(node, fieldType)) == "bool"
		item.typeName = typeNameOf(run.text(run.field(node, fieldType)))
	case kindSplatList, kindSplatDict:
		item.name = run.nameOf(node)
		item.isSplat, item.isKwargs = true, kind == kindSplatDict
	default:
		return param{}, false
	}
	return item, true
}

func (run *collector) isSplat(kind string) bool {
	return kind == kindSplatList || kind == kindSplatDict
}

func (run *collector) nameOf(node *ts.Node) string {
	if node == nil {
		return ""
	}
	if run.kindOf(node) == kindIdentifier {
		return run.text(node)
	}
	return run.nameOf(node.NamedChild(0))
}

func (run *collector) summarize(fn *syntax.Function, params []param) {
	for _, item := range params {
		if item.isRecv {
			continue
		}
		fn.Params++
		if item.isAfterStar || item.isKwargs {
			fn.NamedOnly++
		}
		if item.isBool {
			fn.Flags = append(fn.Flags, syntax.Param{
				Name: item.name, Line: item.line, Named: item.isAfterStar, Pos: fn.Params - 1,
			})
		}
	}
}

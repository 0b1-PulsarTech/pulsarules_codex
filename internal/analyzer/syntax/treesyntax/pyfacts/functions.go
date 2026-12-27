package pyfacts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

type identity struct {
	name          string
	kind          syntax.FunctionKind
	isBound       bool
	skipsReceiver bool
}

func (run *collector) enter(kind string, node *ts.Node) bool {
	if kind != kindFunction && kind != kindLambda {
		return false
	}
	run.record(kind, node)
	run.frames = append(run.frames, len(run.out.Functions)-1)
	return true
}

func (run *collector) record(kind string, node *ts.Node) {
	who := run.identify(kind, node)
	body := run.field(node, fieldBody)
	first, last := run.line(node), run.line(node)
	if body != nil {
		first, last = run.headerEnd(kind, body), run.endLine(body)
	}
	fn := syntax.Function{
		Name: who.name, Kind: who.kind, Line: run.line(node), BodyStart: first, BodyEnd: last,
		Complexity: 1,
		Nested:     who.kind == syntax.FuncClosure && !who.isBound && len(run.frames) > 0,
		Override:   kind == kindFunction && run.isOverride(node),
	}
	if kind == kindFunction {
		fn.Async = body != nil && run.isCoroutine(node, body)
		fn.Class = run.memberClass(node)
		fn.TopLevel = run.isModuleLevel(node)
	}
	params := run.parameters(node, who)
	run.summarize(&fn, params)
	if kind == kindFunction {
		run.addSignatureNames(who, run.line(node), params, run.decorators(node))
	}
	run.out.Functions = append(run.out.Functions, fn)
	if kind == kindFunction && body != nil {
		run.addBlocks(body)
	}
}

func (run *collector) headerEnd(kind string, body *ts.Node) int {
	if kind == kindLambda {
		return run.line(body)
	}
	const kindComment = "comment"
	before := body.PrevSibling()
	for before != nil && run.kindOf(before) == kindComment {
		before = before.PrevSibling()
	}
	if before == nil {
		return run.line(body)
	}
	return run.endLine(before)
}

func (run *collector) identify(kind string, node *ts.Node) identity {
	if kind == kindLambda {
		return run.lambdaIdentity(node)
	}
	who := identity{name: run.text(run.field(node, fieldName)), kind: syntax.FuncFunction}
	if !run.inClass(node) {
		return who
	}
	who.skipsReceiver = true
	who.kind = syntax.FuncMethod
	switch {
	case run.isAccessor(node):
		who.kind = syntax.FuncAccessor
	case who.name == "__init__":
		who.kind = syntax.FuncConstructor
	}
	return who
}

func (run *collector) lambdaIdentity(node *ts.Node) identity {
	who := identity{name: syntax.LambdaName, kind: syntax.FuncClosure}
	parent := node.Parent()
	if parent == nil || run.kindOf(parent) != kindAssignment {
		return who
	}
	target, value := run.field(parent, fieldLeft), run.field(parent, fieldRight)
	if target != nil && value != nil && value.StartByte() == node.StartByte() &&
		run.kindOf(target) == kindIdentifier {
		who.name, who.isBound = run.text(target), true
	}
	return who
}

func (run *collector) inClass(node *ts.Node) bool {
	parent := node.Parent()
	if parent != nil && run.kindOf(parent) == kindDecorated {
		parent = parent.Parent()
	}
	if parent == nil || run.kindOf(parent) != kindBlock {
		return false
	}
	owner := parent.Parent()
	return owner != nil && run.kindOf(owner) == kindClass
}

func (run *collector) isAccessor(node *ts.Node) bool {
	return slices.ContainsFunc(run.decorators(node), func(text string) bool {
		return text == "property" || strings.HasSuffix(text, "cached_property") ||
			strings.HasSuffix(text, ".setter") || strings.HasSuffix(text, ".getter") ||
			strings.HasSuffix(text, ".deleter")
	})
}

func (run *collector) isOverride(node *ts.Node) bool {
	return slices.ContainsFunc(run.decorators(node), func(text string) bool {
		return text == "override" || strings.HasSuffix(text, ".override")
	})
}

func (run *collector) decorators(node *ts.Node) []string {
	parent := node.Parent()
	if parent == nil || run.kindOf(parent) != kindDecorated {
		return nil
	}
	var texts []string
	for idx := range parent.NamedChildCount() {
		if child := parent.NamedChild(idx); run.kindOf(child) == kindDecorator {
			texts = append(texts, strings.TrimPrefix(run.text(child), "@"))
		}
	}
	return texts
}

func (run *collector) kindOf(node *ts.Node) string { return node.Type(run.lang) }

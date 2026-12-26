package errortexts

import (
	"slices"
	"strings"

	ts "github.com/odvcencio/gotreesitter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

const Caps = syntax.CapErrorTexts

type catchBinding struct {
	name  string
	depth int
}

type scan struct {
	lang      *ts.Language
	source    []byte
	constants map[string]string
	facts     []syntax.ErrorText
}

func Collect(root *ts.Node, lang *ts.Language, source []byte) []syntax.ErrorText {
	run := &scan{lang: lang, source: source, constants: constantsOf(root, lang, source)}
	run.walk(root, textalias.Stack[*ts.Node]{}.Push(), nil)
	return run.facts
}

func (run *scan) walk(
	node *ts.Node, stack textalias.Stack[*ts.Node], catches []catchBinding,
) {
	if node == nil || node.IsError() || node.IsMissing() {
		return
	}
	const (
		kindFunction = "function_definition"
		kindLambda   = "lambda"
		kindExcept   = "except_clause"
		kindFor      = "for_statement"
	)
	kind := node.Type(run.lang)
	switch kind {
	case kindFunction, kindLambda:
		stack = run.enterFunction(stack, node)
	case kindFor:
		stack = run.enterLoop(stack, node)
	case "block":
		stack = stack.Push()
	case kindExcept:
		if alias := catchAlias(node, run); alias != "" {
			catches = append(slices.Clone(catches), catchBinding{
				name: alias, depth: len(stack),
			})
		}
	}
	switch kind {
	case kindAssignment:
		run.recordAssign(stack, node)
	case "augmented_assignment":
		run.hideTargets(stack.Top(), node.ChildByFieldName("left", run.lang))
	case "named_expression":
		run.recordNamed(stack, node)
	}
	run.check(node, stack, catches)
	for idx := range node.NamedChildCount() {
		run.walk(node.NamedChild(idx), stack, catches)
	}
}

func catchAlias(node *ts.Node, run *scan) string {
	alias := node.ChildByFieldName("alias", run.lang)
	if alias != nil && alias.Type(run.lang) == kindIdentifier {
		return run.text(alias)
	}
	named := node.NamedChild(0)
	if named == nil || named.Type(run.lang) != "as_pattern" ||
		named.NamedChildCount() == 0 {
		return ""
	}
	target := named.NamedChild(named.NamedChildCount() - 1)
	if target.Type(run.lang) == "as_pattern_target" && target.NamedChildCount() > 0 {
		target = target.NamedChild(target.NamedChildCount() - 1)
	}
	if target.Type(run.lang) == kindIdentifier {
		return run.text(target)
	}
	return ""
}

func (run *scan) isCaught(site matchSite, match textMatch) bool {
	if match.conversion && strings.Contains(match.source, ".") {
		return false
	}
	first, _, _ := strings.Cut(match.source, ".")
	at := int(site.node.StartByte())
	for _, binding := range site.catches {
		if binding.name != first {
			continue
		}
		if !site.stack[binding.depth:].Bound(first, at) {
			return true
		}
	}
	return false
}

func (run *scan) line(node *ts.Node) int { return int(node.StartPoint().Row) + 1 }

func (run *scan) text(node *ts.Node) string {
	if node == nil {
		return ""
	}
	return node.Text(run.source)
}

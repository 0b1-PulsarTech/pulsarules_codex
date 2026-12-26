package errortexts

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapErrorTexts

type catchBinding struct {
	name  string
	depth int
}

type scan struct {
	text      string
	lines     tsparse.Lines
	constants map[string]string
	facts     []syntax.ErrorText
}

func Collect(root *ast.SourceFile, text string) []syntax.ErrorText {
	run := &scan{
		text: text, lines: tsparse.NewLines(text), constants: constantsOf(root.AsNode()),
	}
	run.walk(root.AsNode(), nil, nil)
	return run.facts
}

func (run *scan) walk(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	switch node.Kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		stack = run.enterFunction(stack, node)
	case ast.KindBlock, ast.KindCaseClause, ast.KindDefaultClause:
		stack = pushScope(stack)
	case ast.KindIfStatement:
		run.walkIf(node, stack, catches)
		return
	case ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement:
		run.walkFor(node, stack, catches)
		return
	case ast.KindCatchClause:
		run.walkCatch(node, stack, catches)
		return
	}
	run.recordBinding(node, stack)
	run.check(node, stack, catches)
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child, stack, catches)
		return false
	})
}

func (run *scan) walkIf(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	stmt := node.AsIfStatement()
	run.walk(stmt.Expression, stack, catches)
	run.walkBranch(stmt.ThenStatement, stack, catches)
	run.walkBranch(stmt.ElseStatement, stack, catches)
}

func (run *scan) walkBranch(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	if node == nil {
		return
	}
	run.walk(node, pushScope(stack), catches)
}

func (run *scan) walkFor(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	stack = pushScope(stack)
	scope := topScope(stack)
	if initializer := node.Initializer(); initializer != nil {
		if initializer.Kind == ast.KindVariableDeclarationList {
			hideDeclarationNames(scope, initializer)
		} else {
			hidePatternNames(scope, initializer)
		}
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child, stack, catches)
		return false
	})
}

func (run *scan) walkCatch(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	stack = pushScope(stack)
	catchScope := topScope(stack)
	depth := len(stack) - 1
	clause := node.AsCatchClause()
	if clause.VariableDeclaration != nil {
		names := bindingNames(clause.VariableDeclaration.Name())
		for _, name := range names {
			catchScope.Hide(name, textalias.Span{})
		}
		if len(names) > 0 {
			catches = append(slices.Clone(catches), catchBinding{
				name: names[0], depth: depth,
			})
		}
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child, stack, catches)
		return false
	})
}

func (run *scan) isCaught(site matchSite, match textMatch) bool {
	if match.conversion && strings.Contains(match.source, ".") {
		return false
	}
	first, _, _ := strings.Cut(match.source, ".")
	at := site.node.Pos()
	for _, binding := range site.catches {
		if binding.name != first {
			continue
		}
		if !site.stack.HiddenFrom(first, at, binding.depth+1) {
			return true
		}
	}
	return false
}

package errortexts

import (
	"slices"
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (run *scan) check(node *ast.Node, stack []*scope, catches []string) {
	switch node.Kind {
	case ast.KindBinaryExpression:
		run.checkBinary(node, stack, catches)
	case ast.KindCallExpression:
		run.checkCall(node, stack, catches)
	case ast.KindSwitchStatement:
		run.checkSwitch(node, stack, catches)
	}
}

func (run *scan) checkBinary(node *ast.Node, stack []*scope, catches []string) {
	binary := node.AsBinaryExpression()
	switch binary.OperatorToken.Kind {
	case ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
		ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken:
	default:
		return
	}
	run.checkPair(binary.Left, binary.Right, site{node: node, stack: stack, catches: catches})
}

type site struct {
	node    *ast.Node
	stack   []*scope
	catches []string
}

func (run *scan) checkPair(left, right *ast.Node, at site) {
	if source, ok := run.sourceOfSeen(left, at.stack, map[visitKey]bool{}); ok {
		if text, known := run.knownText(right); known {
			run.add(at.node, source, text, at.catches)
			return
		}
	}
	if source, ok := run.sourceOfSeen(right, at.stack, map[visitKey]bool{}); ok {
		if text, known := run.knownText(left); known {
			run.add(at.node, source, text, at.catches)
		}
	}
}

func (run *scan) checkCall(node *ast.Node, stack []*scope, catches []string) {
	callee := node.Expression()
	args := node.Arguments()
	if callee.Kind != ast.KindPropertyAccessExpression || len(args) == 0 {
		return
	}
	switch callee.Name().Text() {
	case "includes", "startsWith", "endsWith":
	default:
		return
	}
	source, ok := run.sourceOfSeen(callee.Expression(), stack, map[visitKey]bool{})
	if !ok {
		return
	}
	if text, known := run.knownText(args[0]); known {
		run.add(node, source, text, catches)
	}
}

func (run *scan) checkSwitch(node *ast.Node, stack []*scope, catches []string) {
	stmt := node.AsSwitchStatement()
	if stmt.Expression == nil || stmt.CaseBlock == nil {
		return
	}
	source, ok := run.sourceOfSeen(stmt.Expression, stack, map[visitKey]bool{})
	if !ok {
		return
	}
	for _, clause := range stmt.CaseBlock.AsCaseBlock().Clauses.Nodes {
		if clause.Kind != ast.KindCaseClause {
			continue
		}
		if text, known := run.knownText(clause.Expression()); known {
			run.add(node, source, text, catches)
			return
		}
	}
}

func (run *scan) add(node *ast.Node, source, text string, catches []string) {
	first, _, _ := strings.Cut(source, ".")
	run.facts = append(run.facts, syntax.ErrorText{
		Line:   run.lines.Of(scanner.SkipTrivia(run.text, node.Pos())),
		Source: source,
		Caught: slices.Contains(catches, first),
		Text:   text,
	})
}

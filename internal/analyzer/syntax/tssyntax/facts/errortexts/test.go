package errortexts

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

type matchSite struct {
	node    *ast.Node
	stack   textalias.Stack[*ast.Node]
	catches []catchBinding
}

func (run *scan) check(
	node *ast.Node, stack textalias.Stack[*ast.Node], catches []catchBinding,
) {
	switch node.Kind {
	case ast.KindBinaryExpression:
		run.checkBinary(node, matchSite{node: node, stack: stack, catches: catches})
	case ast.KindCallExpression:
		run.checkCall(node, matchSite{node: node, stack: stack, catches: catches})
	case ast.KindSwitchStatement:
		run.checkSwitch(node, matchSite{node: node, stack: stack, catches: catches})
	}
}

func (run *scan) checkBinary(node *ast.Node, site matchSite) {
	binary := node.AsBinaryExpression()
	switch binary.OperatorToken.Kind {
	case ast.KindEqualsEqualsEqualsToken, ast.KindExclamationEqualsEqualsToken,
		ast.KindEqualsEqualsToken, ast.KindExclamationEqualsToken:
	default:
		return
	}
	run.checkPair(binary.Left, binary.Right, site)
}

func (run *scan) checkPair(left, right *ast.Node, site matchSite) {
	at := site.node.Pos()
	if match, ok := run.sourceOf(left, site.stack, at); ok {
		if text, known := run.knownText(right, site.stack, at); known {
			run.add(site, match, text)
			return
		}
	}
	if match, ok := run.sourceOf(right, site.stack, at); ok {
		if text, known := run.knownText(left, site.stack, at); known {
			run.add(site, match, text)
		}
	}
}

func (run *scan) checkCall(node *ast.Node, site matchSite) {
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
	match, ok := run.sourceOf(callee.Expression(), site.stack, site.node.Pos())
	if !ok {
		return
	}
	if text, known := run.knownText(args[0], site.stack, site.node.Pos()); known {
		run.add(site, match, text)
	}
}

func (run *scan) checkSwitch(node *ast.Node, site matchSite) {
	stmt := node.AsSwitchStatement()
	if stmt.Expression == nil || stmt.CaseBlock == nil {
		return
	}
	match, ok := run.sourceOf(stmt.Expression, site.stack, node.Pos())
	if !ok {
		return
	}
	for _, clause := range stmt.CaseBlock.AsCaseBlock().Clauses.Nodes {
		if clause.Kind != ast.KindCaseClause {
			continue
		}
		if text, known := run.knownText(clause.Expression(), site.stack, node.Pos()); known {
			run.add(site, match, text)
			return
		}
	}
}

func (run *scan) add(site matchSite, match textMatch, text string) {
	run.facts = append(run.facts, syntax.ErrorText{
		Line:   run.lineAt(site.node),
		Source: match.source,
		Caught: run.isCaught(site, match),
		Text:   text,
	})
}

func (run *scan) lineAt(node *ast.Node) int {
	return run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
}

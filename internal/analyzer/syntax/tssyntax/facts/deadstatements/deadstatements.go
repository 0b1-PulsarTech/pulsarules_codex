package deadstatements

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapDeadStatements

type scan struct {
	text  string
	lines tsparse.Lines
	found []syntax.DeadStatement
	each  ast.Visitor
}

func Collect(root *ast.SourceFile, text string) []syntax.DeadStatement {
	run := &scan{text: text, lines: tsparse.NewLines(text)}
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	run.walk(root.AsNode())
	return run.found
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	switch node.Kind {
	case ast.KindBlock, ast.KindSourceFile, ast.KindModuleBlock,
		ast.KindCaseClause, ast.KindDefaultClause:
		run.block(node)
	}
	node.ForEachChild(run.each)
}

func (run *scan) block(node *ast.Node) {
	statements := node.Statements()
	exitIndex := -1
	var exit syntax.Exit
	for index, stmt := range statements {
		kind, token := Leaving(stmt.Kind)
		if kind == syntax.ExitNone {
			continue
		}
		exitIndex = index
		exit = syntax.Exit{Line: run.lineOf(stmt), Kind: kind, Token: token}
		break
	}
	if exitIndex < 0 {
		return
	}
	inClause := node.Kind == ast.KindCaseClause || node.Kind == ast.KindDefaultClause
	for _, stmt := range statements[exitIndex+1:] {
		if run.isIgnored(stmt, inClause) {
			continue
		}
		run.found = append(run.found, syntax.DeadStatement{Line: run.lineOf(stmt), Exit: exit})
		return
	}
}

func (run *scan) isIgnored(stmt *ast.Node, inClause bool) bool {
	switch stmt.Kind {
	case ast.KindFunctionDeclaration, ast.KindInterfaceDeclaration,
		ast.KindTypeAliasDeclaration, ast.KindEmptyStatement,
		ast.KindSingleLineCommentTrivia, ast.KindMultiLineCommentTrivia:
		return true
	case ast.KindBreakStatement:
		return inClause
	case ast.KindVariableStatement:
		return ast.HasSyntacticModifier(stmt, ast.ModifierFlagsAmbient) ||
			isUninitializedVar(stmt)
	}
	return ast.HasSyntacticModifier(stmt, ast.ModifierFlagsAmbient)
}

func isUninitializedVar(stmt *ast.Node) bool {
	list := stmt.AsVariableStatement().DeclarationList
	if list.Flags&ast.NodeFlagsBlockScoped != 0 {
		return false
	}
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		if decl.Initializer() != nil {
			return false
		}
	}
	return true
}

func (run *scan) lineOf(node *ast.Node) int {
	return run.lines.Of(scanner.SkipTrivia(run.text, node.Pos()))
}

func Leaving(kind ast.Kind) (syntax.ExitKind, string) {
	switch kind {
	case ast.KindReturnStatement:
		return syntax.ExitReturn, "return"
	case ast.KindThrowStatement:
		return syntax.ExitPanic, "throw"
	case ast.KindBreakStatement:
		return syntax.ExitBranch, "break"
	case ast.KindContinueStatement:
		return syntax.ExitBranch, "continue"
	}
	return syntax.ExitNone, ""
}

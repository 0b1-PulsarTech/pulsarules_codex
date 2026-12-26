package errortexts

import (
	"slices"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapErrorTexts

type assignment struct {
	count int
	rhs   *ast.Node
}

type scope struct {
	assignments map[string]*assignment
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

func (run *scan) walk(node *ast.Node, stack []*scope, catches []string) {
	if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if isFunction(node.Kind) {
		if body := node.Body(); body != nil {
			stack = append(slices.Clone(stack), run.scopeOf(body))
		}
	}
	if node.Kind == ast.KindCatchClause {
		if clause := node.AsCatchClause(); clause.VariableDeclaration != nil {
			name := clause.VariableDeclaration.Name()
			if name != nil && name.Kind == ast.KindIdentifier {
				catches = append(slices.Clone(catches), name.Text())
			}
		}
	}
	run.check(node, stack, catches)
	node.ForEachChild(func(child *ast.Node) bool {
		run.walk(child, stack, catches)
		return false
	})
}

func isFunction(kind ast.Kind) bool {
	switch kind {
	case ast.KindFunctionDeclaration, ast.KindFunctionExpression, ast.KindArrowFunction,
		ast.KindMethodDeclaration, ast.KindConstructor, ast.KindGetAccessor, ast.KindSetAccessor:
		return true
	}
	return false
}

func (run *scan) scopeOf(body *ast.Node) *scope {
	found := &scope{assignments: map[string]*assignment{}}
	run.collectAssignments(body, found)
	return found
}

func (run *scan) collectAssignments(node *ast.Node, found *scope) {
	if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 || isFunction(node.Kind) {
		return
	}
	switch node.Kind {
	case ast.KindVariableDeclarationList:
		for _, decl := range node.AsVariableDeclarationList().Declarations.Nodes {
			if decl.Kind != ast.KindVariableDeclaration {
				continue
			}
			name, init := decl.Name(), decl.Initializer()
			if name != nil && name.Kind == ast.KindIdentifier && init != nil {
				addAssignment(found, name.Text(), init)
			}
		}
	case ast.KindBinaryExpression:
		binary := node.AsBinaryExpression()
		op := binary.OperatorToken.Kind
		if ast.IsAssignmentOperator(op) && binary.Left.Kind == ast.KindIdentifier {
			var rhs *ast.Node
			if op == ast.KindEqualsToken {
				rhs = binary.Right
			}
			addAssignment(found, binary.Left.Text(), rhs)
		}
	}
	node.ForEachChild(func(child *ast.Node) bool {
		run.collectAssignments(child, found)
		return false
	})
}

func addAssignment(found *scope, name string, rhs *ast.Node) {
	item := found.assignments[name]
	if item == nil {
		item = &assignment{}
		found.assignments[name] = item
	}
	item.count++
	if item.count > 1 {
		item.rhs = nil
		return
	}
	item.rhs = rhs
}

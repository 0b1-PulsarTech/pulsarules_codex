package errortexts

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/textalias"
)

func constantsOf(root *ast.Node) map[string]string {
	values := map[string]string{}
	conflicts := map[string]bool{}
	var visit func(*ast.Node)
	visit = func(node *ast.Node) {
		if node == nil || node.Flags&ast.NodeFlagsReparsed != 0 {
			return
		}
		if node.Kind == ast.KindVariableDeclarationList &&
			node.Flags&ast.NodeFlagsConst != 0 {
			for _, decl := range node.AsVariableDeclarationList().Declarations.Nodes {
				if decl.Kind != ast.KindVariableDeclaration {
					continue
				}
				name, init := decl.Name(), decl.Initializer()
				if name == nil || name.Kind != ast.KindIdentifier || init == nil {
					continue
				}
				value, ok := plainStringLiteral(init)
				if !ok {
					continue
				}
				if previous, seen := values[name.Text()]; seen && previous != value {
					conflicts[name.Text()] = true
					continue
				}
				values[name.Text()] = value
			}
		}
		node.ForEachChild(func(child *ast.Node) bool {
			visit(child)
			return false
		})
	}
	visit(root)
	for name := range conflicts {
		delete(values, name)
	}
	return values
}

func plainStringLiteral(node *ast.Node) (string, bool) {
	node = unwrap(node)
	if node == nil {
		return "", false
	}
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		return node.Text(), true
	}
	return "", false
}

func (run *scan) blankLiteral(node *ast.Node) bool {
	text, ok := plainStringLiteral(node)
	return ok && strings.TrimSpace(text) == ""
}

func (run *scan) knownText(
	node *ast.Node, stack textalias.Stack[*ast.Node], at int,
) (string, bool) {
	node = unwrap(node)
	if node == nil {
		return "", false
	}
	if text, ok := plainStringLiteral(node); ok {
		return text, true
	}
	if node.Kind == ast.KindIdentifier {
		if stack.Bound(node.Text(), at) {
			return "", false
		}
		text, found := run.constants[node.Text()]
		return text, found
	}
	return "", false
}

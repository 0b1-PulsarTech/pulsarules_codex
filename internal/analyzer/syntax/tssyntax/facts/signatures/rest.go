package signatures

import (
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func (read reader) rest(node *ast.Node) syntax.Rest {
	params := node.Parameters()
	body := node.Body()
	if len(params) == 0 || body == nil {
		return syntax.Rest{}
	}
	last := params[len(params)-1]
	name := last.Name()
	if last.AsParameterDeclaration().DotDotDotToken == nil || name == nil ||
		name.Kind != ast.KindIdentifier {
		return syntax.Rest{}
	}
	found := syntax.Rest{Name: name.Text(), Line: read.lineOf(name)}
	scan := restScan{reader: read, name: found.Name}
	scan.visitBody(body)
	found.Reads = scan.lines
	return found
}

type restScan struct {
	reader
	name  string
	lines []int
}

func (scan *restScan) children(node *ast.Node) {
	node.ForEachChild(func(child *ast.Node) bool {
		scan.visit(child)
		return false
	})
}

func (scan *restScan) visitBody(body *ast.Node) {
	if body.Kind != ast.KindBlock {
		scan.visit(body)
		return
	}
	for _, stmt := range body.Statements() {
		scan.visit(stmt)
	}
}

func (scan *restScan) block(node *ast.Node) {
	for _, stmt := range node.Statements() {
		if stmt.Kind == ast.KindVariableStatement &&
			scan.declares(stmt.AsVariableStatement().DeclarationList) {
			return
		}
		scan.visit(stmt)
	}
}

func (scan *restScan) visit(node *ast.Node) {
	if node.Kind == ast.KindBlock {
		scan.block(node)
		return
	}
	if scan.shadows(node) {
		return
	}
	if node.Kind == ast.KindElementAccessExpression {
		target := node.AsElementAccessExpression().Expression
		if target.Kind == ast.KindIdentifier && target.Text() == scan.name {
			scan.lines = append(scan.lines, scan.lineOf(node))
		}
	}
	scan.children(node)
}

func (scan *restScan) shadows(node *ast.Node) bool {
	switch node.Kind {
	case ast.KindCatchClause:
		decl := node.AsCatchClause().VariableDeclaration
		return decl != nil && decl.Name() != nil && decl.Name().Kind == ast.KindIdentifier &&
			decl.Name().Text() == scan.name
	case ast.KindForStatement, ast.KindForInStatement, ast.KindForOfStatement:
		init := node.Initializer()
		return init != nil && init.Kind == ast.KindVariableDeclarationList && scan.declares(init)
	}
	if node.FunctionLikeData() == nil {
		return false
	}
	for _, param := range node.Parameters() {
		if param.Name() != nil && param.Name().Kind == ast.KindIdentifier &&
			param.Name().Text() == scan.name {
			return true
		}
	}
	return false
}

func (scan *restScan) declares(list *ast.Node) bool {
	for _, decl := range list.AsVariableDeclarationList().Declarations.Nodes {
		if name := decl.Name(); name != nil && name.Kind == ast.KindIdentifier &&
			name.Text() == scan.name {
			return true
		}
	}
	return false
}

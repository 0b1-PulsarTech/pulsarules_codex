package calls

import (
	"strings"

	"github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"
	"github.com/Zzzen/typescript-go/use-at-your-own-risk/scanner"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/tssyntax/tsparse"
)

const Caps = syntax.CapCalls | syntax.CapRefs | syntax.CapFields

type Facts struct {
	Calls         []syntax.Call
	Constructions []syntax.Call
	Refs          []syntax.Ref
	Fields        []syntax.Field
	Escapes       []syntax.Escape
}

type scan struct {
	text  string
	lines tsparse.Lines
	bound map[string]binding
	facts Facts
	each  ast.Visitor
}

func Collect(root *ast.SourceFile, text string) Facts {
	run := &scan{text: text, lines: tsparse.NewLines(text), bound: map[string]binding{}}
	run.bind(root.AsNode().Statements())
	run.each = func(child *ast.Node) bool {
		run.walk(child)
		return false
	}
	root.AsNode().ForEachChild(run.each)
	return run.facts
}

func (run *scan) walk(node *ast.Node) {
	// The parser appends cloned CommonJS export nodes to a JS file's statements.
	if node.Flags&ast.NodeFlagsReparsed != 0 {
		return
	}
	if node.Kind == ast.KindCallExpression {
		run.facts.Calls = append(run.facts.Calls, run.call(node))
	}
	if node.Kind == ast.KindDebuggerStatement {
		run.facts.Calls = append(run.facts.Calls, syntax.Call{
			Line: run.lineAt(node.Pos()), EndLine: run.lines.Of(node.End() - 1),
			Name: "debugger", IsStatement: true,
		})
	}
	if node.Kind == ast.KindNewExpression {
		run.facts.Constructions = append(run.facts.Constructions, run.call(node))
	}
	run.producedRefs(node)
	run.escapes(node)
	run.field(node)
	node.ForEachChild(run.each)
}

func (run *scan) call(node *ast.Node) syntax.Call {
	built := syntax.Call{
		Line:    run.lineAt(node.Pos()),
		EndLine: run.lines.Of(node.End() - 1),
		Assign:  run.assignTarget(node),
		Targets: run.targets(node),

		IsStatement: node.Parent != nil && node.Parent.Kind == ast.KindExpressionStatement,
		IsReturned:  node.Parent != nil && node.Parent.Kind == ast.KindReturnStatement,
	}
	built.Package, built.Name, built.Receiver = run.callee(node.Expression())
	built.Member = run.memberTarget(node)
	if built.Name == "" {
		built.Via = pathOf(node.Expression())
	}
	if built.Package != "" {
		chain, _ := run.chain(node.Expression())
		built.Local = chain[0]
	}
	for _, arg := range node.Arguments() {
		built.Args = append(built.Args, run.arg(arg))
	}
	built.Keys = objectKeys(node.Arguments())
	return built
}

func (run *scan) callee(fun *ast.Node) (pkg, name, receiver string) {
	chain, ok := run.chain(fun)
	if !ok {
		return "", "", ""
	}
	if fun.Kind == ast.KindPropertyAccessExpression {
		receiver = strings.Join(chain[:len(chain)-1], ".")
	}
	if pkg, name, ok = run.resolve(chain); ok {
		return pkg, name, receiver
	}
	return "", chain[len(chain)-1], receiver
}

func (run *scan) chain(node *ast.Node) ([]string, bool) {
	switch node.Kind {
	case ast.KindIdentifier:
		return []string{node.Text()}, true
	case ast.KindThisKeyword:
		return []string{"this"}, true
	case ast.KindPropertyAccessExpression:
		base, ok := run.chain(node.Expression())
		if !ok {
			return nil, false
		}
		return append(base, node.Name().Text()), true
	}
	return nil, false
}

func pathOf(node *ast.Node) string {
	switch node.Kind {
	case ast.KindIdentifier:
		return node.Text()
	case ast.KindThisKeyword:
		return "this"
	case ast.KindCallExpression:
		return pathOf(node.Expression())
	case ast.KindPropertyAccessExpression:
		if base := pathOf(node.Expression()); base != "" {
			return base + "." + node.Name().Text()
		}
	}
	return ""
}

func (run *scan) assignTarget(call *ast.Node) string {
	parent := call.Parent
	if parent == nil {
		return ""
	}
	switch parent.Kind {
	case ast.KindVariableDeclaration:
		name := parent.Name()
		if parent.Initializer() == call && name.Kind == ast.KindIdentifier {
			return name.Text()
		}
	case ast.KindBinaryExpression:
		binary := parent.AsBinaryExpression()
		if binary.OperatorToken.Kind == ast.KindEqualsToken && binary.Right == call &&
			binary.Left.Kind == ast.KindIdentifier {
			return binary.Left.Text()
		}
	}
	return ""
}

func (run *scan) lineAt(offset int) int {
	return run.lines.Of(scanner.SkipTrivia(run.text, offset))
}

func (run *scan) sourceOf(node *ast.Node) string {
	return run.text[scanner.SkipTrivia(run.text, node.Pos()):node.End()]
}

package calls

import "github.com/Zzzen/typescript-go/use-at-your-own-risk/ast"

func textFacts(node *ast.Node) (lead, trail string, isText bool) {
	switch node.Kind {
	case ast.KindStringLiteral, ast.KindNoSubstitutionTemplateLiteral:
		text := node.Text()
		return text, text, true
	case ast.KindTemplateExpression:
		template := node.AsTemplateExpression()
		spans := template.TemplateSpans.Nodes
		tail := spans[len(spans)-1].AsTemplateSpan().Literal.Text()
		return template.Head.Text(), tail, true
	default:
		return "", "", false
	}
}

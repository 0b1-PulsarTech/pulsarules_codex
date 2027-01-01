package gosyntax

import (
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
)

func lineOf(fset *token.FileSet, pos token.Pos) int {
	return fset.Position(pos).Line
}

func functions(fset *token.FileSet, file *ast.File) []syntax.Function {
	var found []syntax.Function
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil {
			continue
		}
		found = append(found, summarizeFunc(fset, fn))
	}
	return found
}

func summarizeFunc(fset *token.FileSet, fn *ast.FuncDecl) syntax.Function {
	kind, class, isPointer := syntax.FuncFunction, "", false
	if fn.Recv != nil {
		kind = syntax.FuncMethod
		if len(fn.Recv.List) > 0 {
			class = receiverType(fn.Recv.List[0].Type)
			_, isPointer = ast.Unparen(fn.Recv.List[0].Type).(*ast.StarExpr)
		}
	}
	summary := syntax.Function{
		Name:            fn.Name.Name,
		Kind:            kind,
		Class:           class,
		PointerReceiver: isPointer,
		Line:            lineOf(fset, fn.Pos()),
		BodyStart:       lineOf(fset, fn.Body.Lbrace),
		BodyEnd:         lineOf(fset, fn.Body.Rbrace),
		Complexity:      cyclomaticComplexity(fn),
		Params:          goast.FieldCount(fn.Type.Params),
		Flags:           boolParams(fset, fn.Type.Params, branchReads(fn.Body)),
	}
	return summary
}

func receiverType(expr ast.Expr) string {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.StarExpr:
		return receiverType(typed.X)
	case *ast.IndexExpr:
		return receiverType(typed.X)
	case *ast.IndexListExpr:
		return receiverType(typed.X)
	case *ast.Ident:
		return typed.Name
	default:
		return ""
	}
}

func branchReads(body *ast.BlockStmt) map[string]bool {
	read := map[string]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.IfStmt:
			collectIdents(typed.Cond, read)
		case *ast.SwitchStmt:
			collectIdents(typed.Tag, read)
		case *ast.CaseClause:
			for _, expr := range typed.List {
				collectIdents(expr, read)
			}
		}
		return true
	})
	return read
}

func collectIdents(expr ast.Expr, into map[string]bool) {
	if expr == nil {
		return
	}
	ast.Inspect(expr, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.Ident:
			into[typed.Name] = true
		case *ast.SelectorExpr:
			collectIdents(typed.X, into)
			return false
		case *ast.CallExpr:
			collectIdents(typed.Fun, into)
			return false
		}
		return true
	})
}

func boolParams(
	fset *token.FileSet, params *ast.FieldList, branched map[string]bool,
) []syntax.Param {
	if params == nil {
		return nil
	}
	var flags []syntax.Param
	pos := 0
	for _, field := range params.List {
		isBool := false
		if ident, ok := field.Type.(*ast.Ident); ok && ident.Name == "bool" {
			isBool = true
		}
		for _, name := range field.Names {
			if isBool {
				flags = append(flags, syntax.Param{
					Name: name.Name, Line: lineOf(fset, name.NamePos),
					Branch: branched[name.Name], Pos: pos,
				})
			}
			pos++
		}
	}
	return flags
}

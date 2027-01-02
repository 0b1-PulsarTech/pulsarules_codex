package earlyuses

import (
	"go/ast"
	"go/token"
	"strconv"
	"strings"
)

func (run *reader) isTested(name string) bool {
	// Only a binding asks which errors the body tests, and most bodies make none.
	if run.tested == nil {
		run.tested = run.testedErrors(run.scanned)
	}
	return run.tested[name]
}

func (run *reader) testedErrors(body *ast.BlockStmt) map[string]bool {
	tested := map[string]bool{}
	mark := func(expr ast.Expr) {
		if ident, isName := ast.Unparen(expr).(*ast.Ident); isName {
			tested[key(ident)] = true
		}
	}
	ast.Inspect(body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.BinaryExpr:
			if typed.Op != token.EQL && typed.Op != token.NEQ {
				break
			}
			if isNil(typed.Y) {
				mark(typed.X)
			}
			if isNil(typed.X) {
				mark(typed.Y)
			}
		case *ast.ReturnStmt:
			if len(typed.Results) > 0 {
				mark(typed.Results[len(typed.Results)-1])
			}
		case *ast.CallExpr:
			switch run.callee(typed).CalleePath() {
			case "errors.Is", "errors.As", "errors.AsType":
				if len(typed.Args) > 0 {
					mark(typed.Args[0])
				}
			case "fmt.Errorf":
				for _, wrapped := range wrappedArgs(typed.Args) {
					mark(wrapped)
				}
			}
		}
		return true
	})
	mark(run.bareError(body))
	return tested
}

func (run *reader) bareError(body *ast.BlockStmt) ast.Expr {
	var signature *ast.FuncType
	switch typed := run.outer.(type) {
	case *ast.FuncDecl:
		signature = typed.Type
	case *ast.FuncLit:
		signature = typed.Type
	}
	if signature == nil || signature.Results == nil || !returnsBare(body) {
		return nil
	}
	names := signature.Results.List[len(signature.Results.List)-1].Names
	if len(names) == 0 {
		return nil
	}
	return names[len(names)-1]
}

func returnsBare(body *ast.BlockStmt) bool {
	isBare := false
	ast.Inspect(body, func(node ast.Node) bool {
		if stmt, isReturn := node.(*ast.ReturnStmt); isReturn && len(stmt.Results) == 0 {
			isBare = true
		}
		// A literal returns its own results.
		_, isLit := node.(*ast.FuncLit)
		return !isLit
	})
	return isBare
}

func isNil(expr ast.Expr) bool {
	ident, isName := ast.Unparen(expr).(*ast.Ident)
	return isName && ident.Obj == nil && ident.Name == "nil"
}

func wrappedArgs(args []ast.Expr) []ast.Expr {
	if len(args) == 0 {
		return nil
	}
	format, isText := args[0].(*ast.BasicLit)
	if !isText {
		return nil
	}
	text, err := strconv.Unquote(format.Value)
	if err != nil {
		return nil
	}
	var wrapped []ast.Expr
	at := 1
	// Every verb takes the next argument; a doubled percent takes none.
	for _, part := range strings.Split(strings.ReplaceAll(text, "%%", ""), "%")[1:] {
		verb := strings.TrimLeft(part, "+-# 0123456789.")
		if strings.HasPrefix(verb, "w") && at < len(args) {
			wrapped = append(wrapped, args[at])
		}
		at++
	}
	return wrapped
}

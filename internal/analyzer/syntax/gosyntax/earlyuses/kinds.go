package earlyuses

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func (run *returns) valueKind(expr ast.Expr) failures.ReturnKind {
	switch typed := expr.(type) {
	case *ast.CallExpr:
		return failures.ReturnCall
	case *ast.CompositeLit:
		if len(typed.Elts) == 0 {
			return failures.ReturnAbsent
		}
	case *ast.Ident:
		if run.isUntouched(typed) {
			return failures.ReturnAbsent
		}
	}
	if isZeroLiteral(expr) {
		return failures.ReturnAbsent
	}
	return failures.ReturnValue
}

func (run *returns) errorKind(expr ast.Expr) failures.ReturnKind {
	if isZeroLiteral(expr) {
		return failures.ReturnAbsent
	}
	switch typed := expr.(type) {
	case *ast.CallExpr:
		path := run.callee(typed).CalleePath()
		if path == "errors.New" || path == "fmt.Errorf" {
			return failures.ReturnError
		}
		return failures.ReturnCall
	case *ast.CompositeLit:
		return failures.ReturnError
	case *ast.UnaryExpr:
		if typed.Op == token.AND {
			return failures.ReturnError
		}
		return failures.ReturnValue
	case *ast.BasicLit, *ast.BinaryExpr:
		return failures.ReturnValue
	case *ast.SelectorExpr:
		// A name of another package is a sentinel; a field of a local may hold nothing.
		if base, isName := typed.X.(*ast.Ident); isName && base.Obj == nil {
			return failures.ReturnError
		}
	case *ast.Ident:
		return run.errorName(typed)
	}
	return failures.ReturnCarried
}

func (run *returns) errorName(ident *ast.Ident) failures.ReturnKind {
	switch {
	case ident.Obj == nil && ident.Name == "true":
		return failures.ReturnValue
	// A name declared outside the function is a sentinel.
	case ident.Obj == nil || !run.isLocal(ident.Obj.Pos()):
		return failures.ReturnError
	case run.isGuarded(ident.Obj.Pos()):
		return failures.ReturnError
	case run.isUntouched(ident):
		return failures.ReturnAbsent
	}
	return failures.ReturnCarried
}

func (run *returns) isLocal(declared token.Pos) bool {
	return run.decl.Pos() <= declared && declared < run.decl.End()
}

func (run *returns) isGuarded(declared token.Pos) bool {
	isFound := false
	// The return sits in the body of an if that found the error.
	ast.Inspect(run.decl.Body, func(node ast.Node) bool {
		branch, isIf := node.(*ast.IfStmt)
		if isIf && branch.Body.Pos() <= run.at && run.at < branch.Body.End() {
			isFound = isFound || isPresent(branch.Cond, declared)
		}
		return true
	})
	return isFound
}

func isPresent(cond ast.Expr, declared token.Pos) bool {
	binary, isBinary := ast.Unparen(cond).(*ast.BinaryExpr)
	if !isBinary {
		return false
	}
	if binary.Op == token.LAND {
		return isPresent(binary.X, declared) || isPresent(binary.Y, declared)
	}
	name, isName := ast.Unparen(binary.X).(*ast.Ident)
	return binary.Op == token.NEQ && isName && name.Obj != nil && name.Obj.Pos() == declared &&
		isZeroLiteral(binary.Y)
}

func (run *returns) isUntouched(ident *ast.Ident) bool {
	if ident.Obj == nil || !run.isLocal(ident.Obj.Pos()) || !run.isDeclaredEmpty(ident) {
		return false
	}
	declared := ident.Obj.Pos()
	returned := map[*ast.Ident]bool{}
	isTouched := false
	// A local declared with no value stays empty while it is only ever returned.
	ast.Inspect(run.decl.Body, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.ReturnStmt:
			for _, result := range typed.Results {
				if name, isName := ast.Unparen(result).(*ast.Ident); isName {
					returned[name] = true
				}
			}
		case *ast.Ident:
			isTouched = isTouched || typed.Obj != nil && typed.Obj.Pos() == declared &&
				typed.Pos() != declared && !returned[typed]
		}
		return true
	})
	return !isTouched
}

func (run *returns) isDeclaredEmpty(ident *ast.Ident) bool {
	switch declared := ident.Obj.Decl.(type) {
	case *ast.ValueSpec:
		return len(declared.Values) == 0
	case *ast.Field:
		return slices.ContainsFunc(run.named, func(name ast.Expr) bool {
			result, isName := name.(*ast.Ident)
			return isName && result.Obj == ident.Obj
		})
	}
	return false
}

func isZeroLiteral(expr ast.Expr) bool {
	switch typed := ast.Unparen(expr).(type) {
	case *ast.Ident:
		return typed.Obj == nil && (typed.Name == "nil" || typed.Name == "false")
	case *ast.BasicLit:
		return slices.Contains([]string{"0", "0.0", `""`, "``"}, typed.Value)
	}
	return false
}

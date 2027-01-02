package earlyuses

import (
	"go/ast"
	"go/token"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/failures"
)

func (run *reader) classify(use *failures.Use, parent ast.Node, child ast.Expr, depth int) bool {
	use.Kind = failures.UseOther
	switch typed := parent.(type) {
	case *ast.SelectorExpr:
		use.Kind = failures.UseMember
	case *ast.StarExpr:
		use.Kind = failures.UseDeref
	case *ast.IndexExpr:
		if typed.X == child {
			use.Kind = failures.UseIndex
		}
	case *ast.SliceExpr:
		if typed.X == child {
			use.Kind = failures.UseIndex
		}
	case *ast.CompositeLit, *ast.KeyValueExpr, *ast.SendStmt:
		use.Kind = failures.UseStored
	case *ast.CallExpr:
		return run.argument(use, typed, child, depth)
	case *ast.BinaryExpr:
		return !isEmptyTest(typed, child)
	case *ast.AssignStmt:
		targets := typed.Lhs
		// A compound target keeps its own value, so it is no other name for this one.
		if typed.Tok != token.ASSIGN && typed.Tok != token.DEFINE {
			targets = nil
		}
		return run.assigned(use, targets, typed.Rhs, child)
	case *ast.ValueSpec:
		names := make([]ast.Expr, len(typed.Names))
		for at, name := range typed.Names {
			names[at] = name
		}
		return run.assigned(use, names, typed.Values, child)
	}
	return true
}

func (run *reader) argument(
	use *failures.Use, call *ast.CallExpr, child ast.Expr, depth int,
) bool {
	if call.Fun == child {
		use.Kind = failures.UseDeref
		return true
	}
	use.Kind, use.Given = failures.UseGiven, run.callee(call).CalleePath()
	if (use.Given != "len" && use.Given != "cap") || depth == 0 {
		return true
	}
	// A size held against a limit is a test of the value, as a comparison with empty is.
	compared, isBinary := run.stack[depth-1].(*ast.BinaryExpr)
	return !isBinary || !isComparison(compared.Op)
}

func (run *reader) assigned(
	use *failures.Use, targets, values []ast.Expr, child ast.Expr,
) bool {
	at := slices.Index(values, child)
	if at < 0 {
		return true
	}
	use.Kind = failures.UseStored
	if len(targets) != len(values) {
		return true
	}
	target, isName := targets[at].(*ast.Ident)
	switch {
	case !isName:
	case target.Name == "_":
		return false
	// A local that takes the whole value is another name for it; a package variable keeps it.
	case target.Obj != nil && run.isInside(target.Obj.Pos()):
		use.Alias = key(target)
	}
	return true
}

func (run *reader) isInside(declared token.Pos) bool {
	return run.outer.Pos() <= declared && declared < run.outer.End()
}

func isComparison(operator token.Token) bool {
	return slices.Contains([]token.Token{
		token.EQL, token.NEQ, token.LSS, token.GTR, token.LEQ, token.GEQ,
	}, operator)
}

func isEmptyTest(binary *ast.BinaryExpr, child ast.Expr) bool {
	other := binary.X
	if ast.Unparen(other) == ast.Unparen(child) {
		other = binary.Y
	}
	return isComparison(binary.Op) && isZeroLiteral(other)
}

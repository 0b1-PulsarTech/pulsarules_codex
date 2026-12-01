package secretlog

import (
	"go/ast"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
)

func loggerVars(file *ast.File, body ast.Node) map[string]bool {
	loggers := map[string]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for idx, rhs := range assign.Rhs {
			call, isCall := rhs.(*ast.CallExpr)
			name, isIdent := assign.Lhs[idx].(*ast.Ident)
			if isCall && isIdent && isLoggerFactory(file, call) {
				loggers[name.Name] = true
			}
		}
		return true
	})
	return loggers
}

func isLoggerFactory(file *ast.File, call *ast.CallExpr) bool {
	return goast.PkgCall(file, call, "log/slog", "New", "Default", "With") ||
		goast.PkgCall(file, call, "log", "New")
}

func isLoggerReceiver(expr ast.Expr, loggers map[string]bool) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return loggers[typed.Name] || endsWithLogger(typed.Name)
	case *ast.SelectorExpr:
		return endsWithLogger(typed.Sel.Name)
	}
	return false
}

func endsWithLogger(name string) bool {
	words := splitWords(name)
	return len(words) > 0 && slices.Contains([]string{"logger", "log"}, words[len(words)-1])
}

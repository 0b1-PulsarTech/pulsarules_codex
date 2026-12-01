package secretlog

import (
	"go/ast"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
)

func isLogCall(file *ast.File, call *ast.CallExpr, loggers map[string]bool) bool {
	if goast.PkgCall(file, call, "log") {
		return true
	}
	if goast.PkgCall(
		file,
		call,
		"fmt",
		"Print",
		"Printf",
		"Println",
		"Fprint",
		"Fprintf",
		"Fprintln",
	) {
		return true
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	isSlogName := len(goast.ImportNames(file, "log/slog")) > 0 && isSlogMethod(sel.Sel.Name)
	if isSlogName && goast.PkgCall(file, call, "log/slog") {
		return true
	}
	if !isLoggerReceiver(sel.X, loggers) {
		return false
	}
	return isSlogName || (len(goast.ImportNames(file, "log")) > 0 && isLogMethod(sel.Sel.Name))
}

func isSlogMethod(name string) bool {
	switch name {
	case "Debug", "Info", "Warn", "Error", "DebugContext", "InfoContext", "WarnContext",
		"ErrorContext", "Log", "LogAttrs":
		return true
	}
	return false
}

func isLogMethod(name string) bool {
	switch name {
	case "Print", "Printf", "Println", "Fatal", "Fatalf", "Fatalln", "Panic", "Panicf", "Panicln":
		return true
	}
	return false
}

func isSlogAttr(file *ast.File, call *ast.CallExpr) bool {
	return goast.PkgCall(file, call, "log/slog", "String", "Any", "Group", "Int", "Bool",
		"Int64", "Uint64", "Float64", "Duration", "Time")
}

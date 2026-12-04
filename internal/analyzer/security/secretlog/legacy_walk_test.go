package secretlog

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

type legacyScan struct {
	fset     *token.FileSet
	fc       pass.FileChange
	file     *ast.File
	reporter finding.Reporter
	imports  map[string]bool
}

func legacyCheckFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	if strings.HasSuffix(fc.Path, "_test.go") {
		return nil
	}
	scan := legacyScan{
		fset: fset, fc: fc, file: file, reporter: reporter,
		imports: goast.AllImportNames(file),
	}
	var findings []finding.Finding
	for _, decl := range file.Decls {
		var loggers map[string]bool
		if fn, isFunc := decl.(*ast.FuncDecl); isFunc && fn.Body != nil {
			loggers = legacyLoggerVars(file, fn.Body)
		}
		findings = append(findings, scan.calls(decl, loggers)...)
	}
	return findings
}

func (scan legacyScan) calls(root ast.Node, loggers map[string]bool) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(root, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !legacyIsLogCall(scan.file, call, loggers) {
			return true
		}
		for _, name := range legacySecretArgs(scan.file, call.Args, scan.imports) {
			findings = append(findings, scan.reporter.At(
				scan.fc.Path,
				scan.fset.Position(call.Pos()).Line,
				fmt.Sprintf(
					"%q looks like a secret and reaches a log or print call; "+
						"logs and script output are stored and shared",
					name,
				),
				"log a redacted form, a length or nothing at all",
			))
		}
		return true
	})
	return findings
}

func legacySecretArgs(file *ast.File, args []ast.Expr, imports map[string]bool) []string {
	names := make([]string, 0, len(args))
	for _, arg := range args {
		names = append(names, legacySecretNames(file, arg, imports)...)
	}
	return names
}

func legacySecretNames(file *ast.File, expr ast.Expr, imports map[string]bool) []string {
	switch typed := expr.(type) {
	case *ast.Ident:
		if !imports[typed.Name] && isSecretName(typed.Name) {
			return []string{typed.Name}
		}
	case *ast.SelectorExpr:
		if isSecretName(typed.Sel.Name) {
			return []string{typed.Sel.Name}
		}
	case *ast.ParenExpr:
		return legacySecretNames(file, typed.X, imports)
	case *ast.StarExpr:
		return legacySecretNames(file, typed.X, imports)
	case *ast.UnaryExpr:
		return legacySecretNames(file, typed.X, imports)
	case *ast.IndexExpr:
		return legacySecretNames(file, typed.X, imports)
	case *ast.SliceExpr:
		return legacySecretNames(file, typed.X, imports)
	case *ast.BinaryExpr:
		return append(
			legacySecretNames(file, typed.X, imports), legacySecretNames(file, typed.Y, imports)...)
	case *ast.CallExpr:
		return legacyCallNames(file, typed, imports)
	}
	return nil
}

func legacyCallNames(file *ast.File, call *ast.CallExpr, imports map[string]bool) []string {
	if legacyIsConversion(call) {
		return legacySecretArgs(file, call.Args, imports)
	}
	if !legacyIsSlogAttr(file, call) {
		return nil
	}
	names := legacySecretArgs(file, call.Args, imports)
	if len(call.Args) > 1 && legacyIsPlainCall(call.Args[1]) {
		return names
	}
	return append(names, legacySecretKey(call)...)
}

func legacyIsPlainCall(expr ast.Expr) bool {
	call, ok := expr.(*ast.CallExpr)
	return ok && !legacyIsConversion(call)
}

func legacyIsConversion(call *ast.CallExpr) bool {
	fun, ok := call.Fun.(*ast.Ident)
	if ok {
		return fun.Name == "string"
	}
	arr, ok := call.Fun.(*ast.ArrayType)
	return ok && arr.Len == nil
}

func legacySecretKey(call *ast.CallExpr) []string {
	if len(call.Args) == 0 {
		return nil
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return nil
	}
	raw, err := strconv.Unquote(lit.Value)
	if err != nil || !isSecretName(raw) {
		return nil
	}
	return []string{raw}
}

func legacyIsLogCall(file *ast.File, call *ast.CallExpr, loggers map[string]bool) bool {
	if goast.PkgCall(file, call, "log") {
		return true
	}
	if goast.PkgCall(
		file, call, "fmt", "Print", "Printf", "Println", "Fprint", "Fprintf", "Fprintln",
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
	if !legacyIsLoggerReceiver(sel.X, loggers) {
		return false
	}
	return isSlogName || (len(goast.ImportNames(file, "log")) > 0 && isLogMethod(sel.Sel.Name))
}

func legacyIsSlogAttr(file *ast.File, call *ast.CallExpr) bool {
	return goast.PkgCall(file, call, "log/slog", "String", "Any", "Group", "Int", "Bool",
		"Int64", "Uint64", "Float64", "Duration", "Time")
}

func legacyLoggerVars(file *ast.File, body ast.Node) map[string]bool {
	loggers := map[string]bool{}
	ast.Inspect(body, func(node ast.Node) bool {
		assign, ok := node.(*ast.AssignStmt)
		if !ok || len(assign.Lhs) != len(assign.Rhs) {
			return true
		}
		for idx, rhs := range assign.Rhs {
			call, isCall := rhs.(*ast.CallExpr)
			name, isIdent := assign.Lhs[idx].(*ast.Ident)
			if isCall && isIdent && legacyIsLoggerFactory(file, call) {
				loggers[name.Name] = true
			}
		}
		return true
	})
	return loggers
}

func legacyIsLoggerFactory(file *ast.File, call *ast.CallExpr) bool {
	return goast.PkgCall(file, call, "log/slog", "New", "Default", "With") ||
		goast.PkgCall(file, call, "log", "New")
}

func legacyIsLoggerReceiver(expr ast.Expr, loggers map[string]bool) bool {
	switch typed := expr.(type) {
	case *ast.Ident:
		return loggers[typed.Name] || endsWithLogger(typed.Name)
	case *ast.SelectorExpr:
		return endsWithLogger(typed.Sel.Name)
	}
	return false
}

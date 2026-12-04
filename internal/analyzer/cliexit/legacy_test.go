package cliexit

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"testing"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/oracletest"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

func TestFindingsMatchLegacyGoWalk(t *testing.T) {
	t.Parallel()

	corpus := oracletest.NewCorpus(t, map[string]string{
		"synthetic.go":      syntheticGo(),
		"synthetic_test.go": syntheticGo(),
	})
	ctx := corpus.Context()
	ctx.Config = &pass.AnalysisConfig{Analyzers: map[string]pass.AnalyzerConfig{
		ID: {Enabled: true, Params: pass.ParamSet{"paths": []any{"**"}}},
	}}
	settings := readSettings(ctx.Params(ID))
	analyzer := NewAnalyzer()
	var legacy []finding.Finding
	for _, fc := range corpus.Changes() {
		if fc.IsTest || fc.Generated || !settings.paths.Match(fc.Path) {
			continue
		}
		file := corpus.Cache.Get(fc.Path)
		legacy = append(legacy, legacyCheckFile(
			analyzer.reporter, corpus.Cache.FileSet(), fc, file, settings.allowed)...)
	}
	oracletest.RequireSame(t, legacy, analyzer.Analyze(ctx))
}

func syntheticGo() string {
	return `package synthetic

import (
	"os"
	sys "syscall"
	. "os"
)

func run(code int) {
	os.Exit(3)
	sys.Exit(-4)
	Exit(5)
	os.Exit(0x7)
	os.Exit(+2)
	os.Exit(1_0)
	os.Exit(99999999999)
	os.Exit(code)
	os.Exit(3, 4)
	os.Exit(1)
}
`
}

func legacyCheckFile(
	reporter finding.Reporter, fset *token.FileSet, fc pass.FileChange, file *ast.File,
	allowed map[int]bool,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || len(call.Args) != 1 {
			return true
		}
		name := legacyExitName(file, call)
		if name == "" {
			return true
		}
		code, isLiteral := legacyIntLiteral(call.Args[0])
		if !isLiteral || allowed[code] {
			return true
		}
		findings = append(findings, reporter.At(
			fc.Path,
			fset.Position(call.Pos()).Line,
			fmt.Sprintf("%s(%d) is outside the uniform CLI exit codes", name, code),
			"exit 0 on success, 1 on failure, 2 on a usage error",
		))
		return true
	})
	return findings
}

func legacyExitName(file *ast.File, call *ast.CallExpr) string {
	for _, importPath := range []string{"os", "syscall"} {
		if goast.PkgCall(file, call, importPath, "Exit") {
			return importPath + ".Exit"
		}
	}
	return ""
}

func legacyIntLiteral(expr ast.Expr) (int, bool) {
	sign := 1
	expr = ast.Unparen(expr)
	if unary, ok := expr.(*ast.UnaryExpr); ok && (unary.Op == token.SUB || unary.Op == token.ADD) {
		if unary.Op == token.SUB {
			sign = -1
		}
		expr = ast.Unparen(unary.X)
	}
	lit, ok := expr.(*ast.BasicLit)
	if !ok || lit.Kind != token.INT {
		return 0, false
	}
	value, err := strconv.ParseInt(lit.Value, 0, 32)
	if err != nil {
		return 0, false
	}
	return sign * int(value), true
}

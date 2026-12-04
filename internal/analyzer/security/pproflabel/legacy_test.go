package pproflabel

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

	corpus := oracletest.NewCorpus(t, map[string]string{"synthetic.go": syntheticGo()})
	reporter := NewAnalyzer().reporter
	legacy := make([]finding.Finding, 0, len(corpus.Paths))
	for _, fc := range corpus.Changes() {
		file := corpus.Cache.Get(fc.Path)
		legacy = append(legacy, legacyCheckFile(corpus.Cache.FileSet(), fc, file, reporter)...)
	}
	oracletest.RequireSame(t, legacy, NewAnalyzer().Analyze(corpus.Context()))
}

func syntheticGo() string {
	return `package synthetic

import (
	"runtime/pprof"
	. "runtime/pprof"
)

func run(email, userID string) {
	pprof.Labels("user_id", userID, "request-id", "x", "Email", email)
	Labels("password", "p")
	pprof.Labels(userID, "token", "api_key", "k")
	_ = pprof.Labels("phone", "1", "route", "r")
}
`
}

func legacyCheckFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !goast.PkgCall(file, call, "runtime/pprof", "Labels") {
			return true
		}
		for _, key := range legacyPIIKeyArgs(call) {
			findings = append(findings, reporter.At(
				fc.Path,
				fset.Position(call.Pos()).Line,
				fmt.Sprintf(
					"pprof.Labels key %q looks like PII; its value reaches panic "+
						"tracebacks under GOTRACEBACK=all - use an opaque correlation "+
						"id (trace/span id) instead",
					key,
				),
				"replace the label value with an opaque trace/span id",
			))
		}
		return true
	})
	return findings
}

func legacyPIIKeyArgs(call *ast.CallExpr) []string {
	var matches []string
	for index := 0; index < len(call.Args); index += 2 {
		lit, ok := call.Args[index].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			continue
		}
		raw, err := strconv.Unquote(lit.Value)
		if err != nil {
			continue
		}
		if isPIILabelKey(normalizeLabelKey(raw)) {
			matches = append(matches, raw)
		}
	}
	return matches
}

package clock

import (
	"go/ast"
	"go/token"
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
		"synthetic_test.go": syntheticTest(),
	})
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
	"time"
	clk "time"
	. "time"
)

type seams struct {
	now, later func() time.Time
	tick       func() clk.Time
	bare       func() Time
	wrapped    func() (time.Time)
	skew       func() int
	pair       func() (time.Time, error)
	named      func() (at time.Time)
	arg        func(int) time.Time
	iface      interface{ Now() time.Time }
}

func run(wait time.Duration) {
	time.Sleep(wait)
	clk.Sleep(wait)
	Sleep(wait)
	_ = struct{ inner func() time.Time }{}
}
`
}

func syntheticTest() string {
	return `package synthetic

import (
	"testing"
	"testing/synctest"
	"time"
)

func TestBubble(t *testing.T, wait time.Duration) {
	time.Sleep(wait)
	synctest.Test(t, func(t *testing.T) {
		time.Sleep(wait)
		go func() { time.Sleep(wait) }()
	})
	time.Sleep(wait)
	synctest.Run(func() {
		time.Sleep(wait)
	})
}
`
}

func legacyCheckFile(
	fset *token.FileSet, fc pass.FileChange, file *ast.File, reporter finding.Reporter,
) []finding.Finding {
	var findings []finding.Finding

	bubbles := legacySynctestBubbles(file)
	ast.Inspect(file, func(node ast.Node) bool {
		switch typed := node.(type) {
		case *ast.CallExpr:
			if goast.PkgCall(file, typed, "time", "Sleep") &&
				!legacyInsideBubble(bubbles, typed.Pos()) {
				hit := reporter.At(
					fc.Path,
					fset.Position(typed.Pos()).Line,
					"time.Sleep call; pace production code on a ticker/context.Done "+
						"and drive test timing with testing/synctest, never a real sleep",
					"replace with a ticker/context wait (production) or synctest.Test (tests)",
				)
				hit.Severity = finding.SeverityInfo
				findings = append(findings, hit)
			}
		case *ast.StructType:
			for _, field := range typed.Fields.List {
				name, ok := legacyClockSeamFieldName(file, field)
				if !ok {
					continue
				}
				findings = append(findings, reporter.At(
					fc.Path,
					fset.Position(field.Pos()).Line,
					"field "+name+" is a now func() time.Time clock-injection seam",
					"drive test timing with testing/synctest instead of seaming time "+
						"with a func() time.Time field; richer code takes an injected Clock",
				))
			}
		}
		return true
	})

	return findings
}

func legacySynctestBubbles(file *ast.File) [][2]token.Pos {
	var bubbles [][2]token.Pos
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok || !goast.PkgCall(file, call, "testing/synctest", "Test", "Run") {
			return true
		}
		for _, arg := range call.Args {
			if lit, isLit := arg.(*ast.FuncLit); isLit {
				bubbles = append(bubbles, [2]token.Pos{lit.Pos(), lit.End()})
			}
		}
		return true
	})
	return bubbles
}

func legacyInsideBubble(bubbles [][2]token.Pos, pos token.Pos) bool {
	for _, bubble := range bubbles {
		if pos >= bubble[0] && pos < bubble[1] {
			return true
		}
	}
	return false
}

func legacyClockSeamFieldName(file *ast.File, field *ast.Field) (string, bool) {
	if len(field.Names) == 0 {
		return "", false
	}
	fn, ok := field.Type.(*ast.FuncType)
	if !ok || fn.Params == nil || len(fn.Params.List) != 0 {
		return "", false
	}
	if fn.Results == nil || len(fn.Results.List) != 1 || len(fn.Results.List[0].Names) != 0 {
		return "", false
	}
	if !goast.PkgRef(file, fn.Results.List[0].Type, "time", "Time") {
		return "", false
	}
	return field.Names[0].Name, true
}

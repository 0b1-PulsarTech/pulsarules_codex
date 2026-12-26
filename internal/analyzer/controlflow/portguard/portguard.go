package portguard

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/identwords"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "port-nil-guard"
	needs = syntax.CapNilGuards
)

type Analyzer struct {
	schema   pass.Schema[settings]
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		schema:   schema(),
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	support := ctx.TestSupport(ID)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if fc.Generated || fc.WithTestSupport(support).IsTest {
			return nil
		}
		var findings []finding.Finding
		for _, guard := range file.NilGuards {
			if !isPort(guard.Operand, cfg.ports) || isLifecycle(guard.Method) ||
				isCollectionRead(guard.Method) {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path,
				guard.Line,
				fmt.Sprintf("%s is checked for absence before a call", guard.Operand),
				"install a stub that does nothing in the constructor and call the port always; "+
					"the option that sets it ignores a nil value",
			))
		}
		return findings
	})
}

func isPort(operand string, ports []string) bool {
	name := operand[strings.LastIndex(operand, ".")+1:]
	words := identwords.SplitLiteralLower(name)
	return len(words) > 0 && slices.Contains(ports, words[len(words)-1])
}

func isLifecycle(method string) bool {
	switch strings.ToLower(method) {
	case "close", "stop", "shutdown", "flush", "dispose", "cancel", "disconnect", "observe",
		"unobserve":
		return true
	}
	return false
}

func isCollectionRead(method string) bool {
	switch strings.ToLower(method) {
	case "map", "filter", "reduce", "foreach", "find", "findindex", "some", "every", "any", "all",
		"join", "pop", "shift", "push", "append", "extend", "slice", "sort", "concat", "flatmap",
		"includes", "contains", "containskey", "get", "keys", "values", "items", "entries", "rows",
		"update", "length", "len", "size", "where", "tolist", "copy", "tostring":
		return true
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "instrumentation-port",
		Needs:    needs,
		Schema:   schema(),
		Summary:  "an instrumentation port checked for nil at the call instead of defaulting to a stub",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Python, language.TypeScript, language.JavaScript,
			language.Svelte, language.Dart,
		},
	}
}

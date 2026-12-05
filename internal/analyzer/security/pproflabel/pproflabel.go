package pproflabel

import (
	"fmt"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "pprof-labels"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		// SeverityError, unlike every other CatAST reporter: a PII label leaking into
		// a panic traceback is a security incident, not a style nit, so it blocks.
		reporter: finding.NewReporter(ID, finding.SeverityError, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(
		syntax.CapCalls,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			labels, ok := vocabulary(file.Language)
			if !ok {
				return nil
			}
			var findings []finding.Finding
			for _, call := range file.Calls {
				if call.Package != labels.pkg || call.Name != labels.name {
					continue
				}
				for _, key := range piiKeyArgs(call) {
					findings = append(findings, analyzer.finding(fc.Path, call.Line, key))
				}
			}
			return findings
		},
	)
}

func (analyzer *Analyzer) finding(path string, line int, key string) finding.Finding {
	return analyzer.reporter.At(
		path,
		line,
		fmt.Sprintf(
			"pprof.Labels key %q looks like PII; its value reaches panic "+
				"tracebacks under GOTRACEBACK=all - use an opaque correlation "+
				"id (trace/span id) instead",
			key,
		),
		"replace the label value with an opaque trace/span id",
	)
}

type labelsCall struct{ pkg, name string }

func vocabulary(lang language.ID) (labelsCall, bool) {
	if lang == language.Go {
		return labelsCall{pkg: "runtime/pprof", name: "Labels"}, true
	}
	return labelsCall{}, false
}

func piiKeyArgs(call syntax.Call) []string {
	var matches []string
	for index := 0; index < len(call.Args); index += 2 {
		arg := call.Args[index]
		if arg.HasStr && isPIILabelKey(normalizeLabelKey(arg.Str)) {
			matches = append(matches, arg.Str)
		}
	}
	return matches
}

func normalizeLabelKey(raw string) string {
	raw = strings.ToLower(raw)
	raw = strings.ReplaceAll(raw, "_", "")
	raw = strings.ReplaceAll(raw, "-", "")
	return raw
}

func isPIILabelKey(key string) bool {
	// PII and secret key names (security.md #9), matched after normalizeLabelKey.
	switch key {
	case "userid", "user", "email", "phone", "token", "password", "passwd", "secret",
		"apikey", "authorization", "ssn", "cpf", "cnpj", "creditcard", "cardnumber":
		return true
	}
	return false
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "security", Needs: syntax.CapCalls, Languages: []language.ID{language.Go},
		Summary:  "a pprof.Labels key that names personal data or a secret",
		Severity: "error",
	}
}

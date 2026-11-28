package nolint

import (
	"go/ast"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const ID = "nolint-reason"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		fset := ctx.ASTCache.FileSet()
		var findings []finding.Finding
		for _, group := range file.Comments {
			for _, comment := range group.List {
				message := problem(comment.Text)
				if message == "" {
					continue
				}
				findings = append(findings, analyzer.reporter.At(
					fc.Path, fset.Position(comment.Slash).Line, message,
					"name the linter and give the reason: //nolint:<linter> // <why>",
				))
			}
		}
		return findings
	})
}

func problem(comment string) string {
	const directive = "//nolint"

	rest, ok := strings.CutPrefix(comment, directive)
	if !ok {
		return ""
	}
	if rest != "" && rest[0] != ':' && rest[0] != ' ' && rest[0] != '\t' {
		return ""
	}
	names, ok := strings.CutPrefix(rest, ":")
	if !ok {
		return "bare //nolint names no linter"
	}
	spec, reason, _ := strings.Cut(names, "//")
	spec = strings.TrimSpace(spec)
	if message := badName(spec); message != "" {
		return message
	}
	if strings.TrimSpace(reason) == "" {
		return directive + ":" + spec + " has no reason after a second //"
	}
	return ""
}

func badName(spec string) string {
	for name := range strings.SplitSeq(spec, ",") {
		switch strings.TrimSpace(name) {
		case "":
			return "bare //nolint names no linter"
		case "all":
			return "//nolint:all disables every linter"
		}
	}
	return ""
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID, Rule: "build"}
}

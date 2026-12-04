package nolint

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID    = "nolint-reason"
	needs = syntax.CapComments
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatSyntax),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if file.Language != language.Go {
			return nil
		}
		var findings []finding.Finding
		for _, comment := range file.Comments {
			message := problem(comment.Text)
			if message == "" {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, comment.Line, message,
				"name the linter and give the reason: //nolint:<linter> // <why>",
			))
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
	return pass.Descriptor{ID: ID, Rule: "build", Needs: needs}
}

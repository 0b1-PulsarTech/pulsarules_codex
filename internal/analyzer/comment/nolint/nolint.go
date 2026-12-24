package nolint

import (
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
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
	silenced := newSilenceCheck(ctx)
	return ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		spec := language.ForExtension(fc.Extension).Comments
		var findings []finding.Finding
		for idx, comment := range file.Comments {
			above := precedingReason(file.Comments[:idx], comment, spec)
			message, hint := judge(file.Language, spec, comment, above)
			// One problem per directive: what it silences is judged once its form is right.
			if message != "" {
				findings = append(
					findings, analyzer.reporter.At(fc.Path, comment.Line, message, hint),
				)
				continue
			}
			findings = append(findings, silenced.judge(analyzer.reporter, located{
				path: fc.Path, lang: file.Language, spec: spec, comment: comment,
				file: file.Comments,
			})...)
		}
		return findings
	})
}

func judge(
	lang language.ID, spec lexer.CommentSyntax, comment syntax.Comment, above string,
) (message, hint string) {
	if lang == language.Go {
		const goHint = "name the linter and give the reason: //nolint:<linter> // <why>"
		return problem(comment.Text), goHint
	}
	body := lexer.CommentBody(comment.Text, spec)
	return foreignProblem(lang, body, above), "name the rule the directive silences, and say why"
}

func precedingReason(
	before []syntax.Comment, comment syntax.Comment, spec lexer.CommentSyntax,
) string {
	if len(before) == 0 {
		return ""
	}
	prev := before[len(before)-1]
	if !prev.Own || prev.Directive || prev.EndLine != comment.Line-1 {
		return ""
	}
	return lexer.CommentBody(prev.Text, spec)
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
		// Words after the directive are prose about it, not a directive.
		if tail := strings.TrimSpace(rest); tail != "" && !strings.HasPrefix(tail, "//") {
			return ""
		}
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
		name = strings.TrimSpace(name)
		if name == "" {
			return "bare //nolint names no linter"
		}
		if strings.EqualFold(name, "all") {
			return "//nolint:all disables every linter"
		}
	}
	return ""
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "build", Needs: needs,
		Summary:  "a suppression with no rule or reason, or for a rule that is off",
		Severity: "warning",
	}
}

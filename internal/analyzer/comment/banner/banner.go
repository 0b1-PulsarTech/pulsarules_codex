package banner

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "top-of-file"

type Analyzer struct {
	schema pass.Schema[settings]
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{schema: schema()}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	extFilter := pass.ExtensionFilter(ctx, ID, cfg.extensions)
	// Required header lines (lexer.ExemptHeaderSpan) are skipped so a hand comment after
	// them is still flagged; a lexer.IsContentStartLine line ends the scan, and a
	// generated file is exempt in full.
	eligible := func(fc pass.FileChange) bool {
		return extFilter(fc) && !fc.Generated && language.ForExtension(fc.Extension).ID != ""
	}
	return ctx.EachUnit(
		syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			if !eligible(fc) {
				return nil
			}
			return append(leadingComment(ctx, fc, file), moduleDocstrings(fc, file)...)
		},
	)
}

func leadingComment(ctx *pass.Context, fc pass.FileChange, file *syntax.File) []finding.Finding {
	if ctx.Sources == nil {
		return nil
	}
	// The header lines are read from the source: a blank line and a hashbang are
	// not comments, so the IR cannot tell whether code precedes a comment.
	src, ok := ctx.Sources.Read(fc.Path)
	if !ok {
		return nil
	}
	lineNum, found := leadingCommentLine(fc.Extension, src, file.Comments)
	if !found {
		return nil
	}
	return []finding.Finding{reporterFor(fc.Extension).At(
		fc.Path,
		lineNum,
		"file starts with a comment",
		"remove the leading comment; no file or package docstrings",
	)}
}

func moduleDocstrings(fc pass.FileChange, file *syntax.File) []finding.Finding {
	var findings []finding.Finding
	for _, site := range file.DocSites {
		if site.Kind != syntax.DocModule || site.Exempt {
			continue
		}
		findings = append(findings, reporterFor(fc.Extension).At(
			fc.Path,
			site.Line,
			"file starts with a module docstring",
			"remove the module docstring; the module name and its public names carry the meaning",
		))
	}
	return findings
}

func defaultExtensions() []string {
	return language.Extensions(
		language.Go, language.Proto, language.SQL, language.Nix, language.Svelte,
		language.TypeScript, language.Dart, language.JavaScript, language.Terraform,
		language.Dockerfile, language.Python, language.Kotlin,
	)
}

func reporterFor(extension string) finding.Reporter {
	severity := finding.SeverityWarning
	if language.ForExtension(extension).ID == language.Go {
		severity = finding.SeverityError
	}
	return finding.NewReporter(ID, severity, finding.CatSyntax)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "comments",
		Summary:  "a file whose first content is a comment or a Python module docstring",
		Severity: "error for Go, warning elsewhere",
		Schema:   schema(),
		Needs:    syntax.CapComments,
	}
}

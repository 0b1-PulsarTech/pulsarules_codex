package packagevar

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/singleuse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const ID = "package-level-var"

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{
		reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST),
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(syntax.CapDeclarations,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			var findings []finding.Finding
			spec := language.ForExtension(fc.Extension).Comments
			for _, decl := range file.Declarations {
				if fc.Generated || !isMutableState(decl) || decl.Exempt != "" ||
					isFrameworkExport(fc.Path, file, decl) || isModuleLogger(file.Language, decl) {
					continue
				}
				marker, isMarked := findLifetimeMarker(file.Comments, spec, decl.Line)
				if isMarked && marker.Reason != "" {
					continue
				}
				if isMarked {
					findings = append(findings, analyzer.reporter.At(
						fc.Path, marker.Line,
						"pulsarules:process-lifetime marker has no stated reason",
						"add a reason after the marker, e.g. pulsarules:process-lifetime <reason>",
					))
					continue
				}
				findings = append(findings, analyzer.stateHit(fc.Path, file.Language, decl))
			}
			return findings
		})
}

func (analyzer *Analyzer) stateHit(
	file string, lang language.ID, decl syntax.Declaration,
) finding.Finding {
	hit := analyzer.reporter.At(file, decl.Line, message(lang, decl), suggestion(lang, decl))
	hit.Symbol = decl.Name
	return hit
}

type site struct {
	file   string
	line   int
	symbol string
}

func DropSingleUseDuplicates(findings []finding.Finding) []finding.Finding {
	reported := make(map[site]bool)
	for _, hit := range findings {
		if hit.AnalyzerID == singleuse.ID {
			reported[site{hit.File, hit.Line, hit.Symbol}] = true
		}
	}
	return slices.DeleteFunc(findings, func(hit finding.Finding) bool {
		return hit.AnalyzerID == ID &&
			reported[site{hit.File, hit.Line, hit.Symbol}]
	})
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "code-smells", Needs: syntax.CapDeclarations | syntax.CapComments,
		Summary:  "a package-level var outside the exempt set",
		Severity: "warning",
		Languages: []language.ID{
			language.Go, language.Dart, language.TypeScript, language.JavaScript,
			language.Svelte, language.Python,
		},
	}
}

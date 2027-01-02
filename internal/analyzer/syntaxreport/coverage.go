package syntaxreport

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Need struct {
	ID        string
	Caps      syntax.Caps
	Languages []language.ID
}

func NeedsOf(descriptors []pass.Descriptor) []Need {
	var needs []Need
	for _, desc := range descriptors {
		if desc.Needs != 0 {
			needs = append(needs, Need{ID: desc.ID, Caps: desc.Needs, Languages: desc.Languages})
		}
	}
	slices.SortFunc(needs, func(left, right Need) int { return strings.Compare(left.ID, right.ID) })
	return needs
}

type shortfall struct {
	files   int
	front   string
	missing syntax.Caps
}

func (analyzer *Analyzer) uncovered(ctx *pass.Context) []finding.Finding {
	reporter := finding.NewReporter(
		idFor(analyzer.language)+"/uncovered", finding.SeverityInfo, finding.CatSyntax)
	var findings []finding.Finding
	for _, need := range analyzer.needs {
		// SQL is a query language with statement facts only; an analyzer reaches it by naming it.
		unscoped := len(need.Languages) == 0 && analyzer.language != language.SQL
		scoped := unscoped || slices.Contains(need.Languages, analyzer.language)
		if !scoped || !ctx.Config.Enabled(need.ID) {
			continue
		}
		gap := analyzer.shortfall(ctx, need.Caps)
		if gap.files == 0 {
			continue
		}
		message := fmt.Sprintf("%s is not covered for %d %s files: %s lacks %s",
			need.ID, gap.files, analyzer.language, gap.front,
			strings.Join(gap.missing.Names(), ", "))
		gapNote := reporter.NewWithSuggestion(
			message,
			"the analyzer did not run on these files; give the front end the fact or accept the gap",
		)
		// The gap is in the reader, so the project it is listed for has nothing to fix.
		gapNote.IsReminder = true
		findings = append(findings, gapNote)
	}
	return findings
}

func (analyzer *Analyzer) shortfall(ctx *pass.Context, needs syntax.Caps) shortfall {
	var gap shortfall
	// The unavailable finding already names these files; a lexer unit would repeat it per analyzer.
	reported := slices.ContainsFunc(ctx.Syntax.Unavailable(), func(entry syntax.Unavailable) bool {
		return entry.Language == analyzer.language
	})
	for _, fc := range ctx.ChangedFiles {
		file, ok := ctx.Syntax.Get(fc.Path)
		if !ok || fc.Generated || file.Language != analyzer.language || file.ParseError != "" {
			continue
		}
		if reported && file.Front == syntax.FrontLexer {
			continue
		}
		if file.Caps.Has(needs) {
			continue
		}
		if gap.files == 0 {
			gap.front = file.Front
		}
		gap.files++
		gap.missing |= file.Caps.Missing(needs)
	}
	return gap
}

func (analyzer *Analyzer) partial(ctx *pass.Context) []finding.Finding {
	reporter := finding.NewReporter(
		idFor(analyzer.language)+"/partial", finding.SeverityInfo, finding.CatSyntax)
	var findings []finding.Finding
	for _, fc := range ctx.ChangedFiles {
		file, ok := ctx.Syntax.Get(fc.Path)
		if !ok || fc.Generated || file.Language != analyzer.language ||
			file.ParseError != "" || len(file.Partial) == 0 {
			continue
		}
		_, skipped := file.Trimmed()
		findings = append(findings, reporter.At(
			fc.Path,
			file.Partial[0].Line,
			fmt.Sprintf("%s was parsed partially: %d functions skipped in %d regions",
				fc.Path, skipped, len(file.Partial)),
			"fix the file if it does not compile; "+
				"if it does, this is a reader limit the config may accept",
		))
	}
	return findings
}

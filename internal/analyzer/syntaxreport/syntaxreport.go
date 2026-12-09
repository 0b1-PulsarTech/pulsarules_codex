package syntaxreport

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

type Analyzer struct {
	language language.ID
	needs    []Need
}

func Languages() []language.ID {
	return []language.ID{
		language.Go, language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
		language.Python, language.SQL,
	}
}

func NewAnalyzer(lang language.ID, needs []Need) *Analyzer {
	return &Analyzer{language: lang, needs: needs}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	return slices.Concat(
		analyzer.unparsed(ctx), analyzer.unavailable(ctx),
		analyzer.uncovered(ctx), analyzer.partial(ctx),
	)
}

func (analyzer *Analyzer) unparsed(ctx *pass.Context) []finding.Finding {
	reporter := finding.NewReporter(
		idFor(analyzer.language)+"/unparsed",
		finding.SeverityWarning,
		finding.CatSyntax,
	)
	var findings []finding.Finding
	for _, fc := range ctx.ChangedFiles {
		file, ok := ctx.Syntax.Get(fc.Path)
		if !ok || fc.Generated || file.Language != analyzer.language || file.ParseError == "" {
			continue
		}
		findings = append(findings, reporter.At(
			fc.Path,
			reasonLine(file.ParseError),
			fmt.Sprintf("%s was not analysed: %s", fc.Path, tidy(file.ParseError)),
			"make the file parse within the limits; until it does, no style rule checks it",
		))
	}
	return findings
}

func (analyzer *Analyzer) unavailable(ctx *pass.Context) []finding.Finding {
	reporter := finding.NewReporter(
		idFor(analyzer.language)+"/unavailable",
		finding.SeverityInfo,
		finding.CatSyntax,
	)
	var findings []finding.Finding
	for _, entry := range ctx.Syntax.Unavailable() {
		if entry.Language != analyzer.language {
			continue
		}
		if entry.Tool != "" {
			ctx.NotRun.Report(idFor(analyzer.language), "binary not found: "+entry.Tool)
		}
		message := fmt.Sprintf(
			"%d %s files not analysed: %s", entry.Files, entry.Language, tidy(entry.Reason))
		findings = append(findings, reporter.NewWithSuggestion(
			message,
			"fix the tool named in the reason and run again; these files were not checked",
		))
	}
	return findings
}

func tidy(reason string) string {
	const maxReasonBytes = 240

	return printable.Head(strings.Join(strings.Fields(reason), " "), maxReasonBytes)
}

func reasonLine(reason string) int {
	// Go reasons carry "file:LINE:COL:" and the other providers carry "line LINE".
	if _, after, found := strings.Cut(reason, "line "); found {
		if line := leadingNumber(after); line > 0 {
			return line
		}
	}
	parts := strings.Split(reason, ":")
	for idx := 0; idx+1 < len(parts); idx++ {
		line, lineErr := strconv.Atoi(parts[idx])
		_, colErr := strconv.Atoi(parts[idx+1])
		if lineErr == nil && colErr == nil && line > 0 {
			return line
		}
	}
	return 0
}

func leadingNumber(text string) int {
	end := 0
	for end < len(text) && text[end] >= '0' && text[end] <= '9' {
		end++
	}
	line, err := strconv.Atoi(text[:end])
	if err != nil {
		return 0
	}
	return line
}

func Describe(lang language.ID) pass.Descriptor {
	return pass.Descriptor{
		ID:       idFor(lang),
		Summary:  "a file that does not parse, or a parser that cannot run",
		Severity: "warning, info",
	}
}

func idFor(lang language.ID) string { return string(lang) + "-syntax" }

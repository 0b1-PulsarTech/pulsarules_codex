package staledoc

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
)

const (
	ID = "stale-doc"
	// The skill a project installs to say it keeps its pages by this rule.
	skill = "documentation"
)

type Analyzer struct {
	schema      pass.Schema[settings]
	reporter    finding.Reporter
	isInstalled func(skill string) bool
}

var _ pass.Analyzer = (*Analyzer)(nil)

func NewAnalyzer(isInstalled func(skill string) bool) *Analyzer {
	return &Analyzer{
		schema:      schema(),
		reporter:    finding.NewReporter(ID, finding.SeverityWarning, finding.CatProject),
		isInstalled: isInstalled,
	}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, _ := analyzer.schema.Decode(ctx.Params(ID))
	if len(cfg.owners) == 0 || ctx.Sources == nil ||
		analyzer.isInstalled == nil || !analyzer.isInstalled(skill) {
		return nil
	}
	changed := changedPaths(ctx)
	code := changedCode(ctx)
	var findings []finding.Finding
	for _, item := range cfg.owners {
		idx := slices.IndexFunc(code, item.code.Match)
		if idx < 0 {
			continue
		}
		missing := slices.DeleteFunc(slices.Clone(item.docs), func(doc string) bool {
			_, exists := ctx.Sources.Read(doc)
			return exists
		})
		for _, doc := range missing {
			findings = append(findings, analyzer.about(
				code[idx], fmt.Sprintf("the page %s that describes this code does not exist", doc),
				"write the page, or correct owners in the config",
			))
		}
		if len(missing) > 0 || slices.ContainsFunc(item.docs, func(doc string) bool {
			return changed[doc]
		}) {
			continue
		}
		look := analyzer.about(
			code[idx],
			fmt.Sprintf(
				"this code changed and %s, which describes it, did not",
				strings.Join(item.docs, " or "),
			),
			"update the page if the change made it wrong; otherwise leave it as it is",
		)
		look.IsReminder = true
		findings = append(findings, look)
	}
	return findings
}

func (analyzer *Analyzer) about(file, message, hint string) finding.Finding {
	hit := analyzer.reporter.At(file, 0, message, hint)
	hit.IsAboutChange = true
	return hit
}

func changedPaths(ctx *pass.Context) map[string]bool {
	changed := make(map[string]bool, len(ctx.ChangedFiles))
	for _, file := range ctx.ChangedFiles {
		changed[filepath.ToSlash(file.Path)] = true
	}
	return changed
}

func changedCode(ctx *pass.Context) []string {
	var code []string
	for _, file := range ctx.ChangedFiles {
		// A test or generated file changes no behavior a page describes.
		if !file.IsTest && !file.Generated && !ctx.Skips.SkipsPath(file.Path) {
			code = append(code, filepath.ToSlash(file.Path))
		}
	}
	slices.Sort(code)
	return code
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "documentation",
		Summary:  "code that changed while the page listed as describing it did not",
		Severity: "warning",
		Schema:   schema(),
	}
}

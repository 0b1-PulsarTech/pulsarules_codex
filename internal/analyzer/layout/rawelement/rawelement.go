package rawelement

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID            = "raw-ui-element"
	ParamElements = "elements"
	ParamAtomsDir = "atoms_dir"
	ParamShapes   = "shapes"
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
	if len(cfg.elements) == 0 && len(cfg.shapes) == 0 {
		return nil
	}
	var findings []finding.Finding
	if len(cfg.elements) > 0 && ctx.Sources != nil {
		findings = append(findings, analyzer.elementsIn(ctx, cfg)...)
	}
	if len(cfg.shapes) > 0 {
		findings = append(findings, analyzer.shapesIn(ctx, cfg.shapes)...)
	}
	return findings
}

func (analyzer *Analyzer) elementsIn(ctx *pass.Context, cfg settings) []finding.Finding {
	atoms := normalizeDir(cfg.atomsDir)
	var findings []finding.Finding
	for _, changed := range ctx.ChangedFiles {
		if changed.Extension != ".svelte" || inDir(changed.Path, atoms) ||
			ctx.Skips.SkipsPath(changed.Path) {
			continue
		}
		if text, ok := ctx.Sources.Read(changed.Path); ok {
			findings = append(
				findings, analyzer.rawIn(changed.Path, string(text), cfg.elements, atoms)...)
		}
	}
	return findings
}

func (analyzer *Analyzer) rawIn(
	file, text string,
	elements []string,
	atoms string,
) []finding.Finding {
	var findings []finding.Finding
	for _, element := range sfc.Elements(text) {
		if !slices.Contains(elements, element.Name) {
			continue
		}
		line := 1 + strings.Count(text[:element.Start], "\n")
		findings = append(findings, analyzer.reporter.At(
			file, line, fmt.Sprintf("raw <%s> is used outside %s", element.Name, atoms),
			"use the atom component, or add one under the atoms directory",
		))
	}
	return findings
}

func normalizeDir(dir string) string {
	return strings.Trim(path.Clean(strings.ReplaceAll(dir, `\`, "/")), "/")
}

func inDir(file, dir string) bool {
	return strings.HasPrefix(file, dir+"/") || strings.Contains(file, "/"+dir+"/")
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "raw-ui-element",
		Summary:  "a raw element used in a file outside atoms_dir",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapMarkup,
		Languages: []language.ID{
			language.Svelte, language.TypeScript, language.JavaScript, language.Dart,
		},
	}
}

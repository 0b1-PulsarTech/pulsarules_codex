package rawelement

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/sfc"
)

var _ pass.Analyzer = (*Analyzer)(nil)

const (
	ID            = "raw-ui-element"
	ParamElements = "elements"
	ParamAtomsDir = "atoms_dir"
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
	elements := cfg.elements
	// Idle until a project names the raw elements its atoms wrap.
	if len(elements) == 0 || ctx.Sources == nil {
		return nil
	}
	atoms := normalizeDir(cfg.atomsDir)
	var findings []finding.Finding
	for _, changed := range ctx.ChangedFiles {
		if changed.Extension != ".svelte" || inDir(changed.Path, atoms) ||
			ctx.Skips.SkipsPath(changed.Path) {
			continue
		}
		if text, ok := ctx.Sources.Read(changed.Path); ok {
			findings = append(
				findings,
				analyzer.rawIn(changed.Path, string(text), elements, atoms)...)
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
		Summary:  "a raw element used in a .svelte file outside atoms_dir",
		Severity: "warning",
		Schema:   schema(),
	}
}

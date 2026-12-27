package typecollision

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/lexer"
)

const (
	ID               = "type-name-collision"
	paramAllow       = "allow"
	paramMinPackages = "min_packages"
	paramSuffixes    = "suffixes"
)

func defaultSuffixes() []string {
	return []string{"Request", "Response", "Query", "Result", "Row", "Item", "Entry"}
}

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatArch)}
}

type site struct {
	file string
	dir  string
	line int
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	cfg, problems := schema().Decode(ctx.Params(ID))
	if refused := analyzer.refusedMinPackages(problems); refused != nil {
		return refused
	}
	minPackages, suffixes, allowed := cfg.minPackages, cfg.suffixes, cfg.allow
	if minPackages == 0 {
		return nil
	}
	sites := collectFacts(ctx, suffixes, allowed)
	var findings []finding.Finding
	for name, found := range sites {
		if len(distinctDirs(found)) < minPackages {
			continue
		}
		for _, self := range found {
			findings = append(findings, analyzer.reporter.At(
				self.file, self.line,
				fmt.Sprintf("type %s is declared in several packages", name),
				"give each type a name unique to its package; other sites: "+
					strings.Join(otherSites(found, self), ", "),
			))
		}
	}
	slices.SortFunc(findings, func(left, right finding.Finding) int {
		return cmp.Or(
			strings.Compare(left.File, right.File), cmp.Compare(left.Line, right.Line),
			strings.Compare(left.Message, right.Message),
		)
	})
	return findings
}

func distinctDirs(found []site) []string {
	var dirs []string
	for _, item := range found {
		if !slices.Contains(dirs, item.dir) {
			dirs = append(dirs, item.dir)
		}
	}
	slices.Sort(dirs)
	return dirs
}

func isQualified(name string, suffixes []string) bool {
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return strings.HasSuffix(name, suffix) && len(name) > len(suffix)
	})
}

func isGenerated(ctx *pass.Context, file string) bool {
	src, ok := ctx.Sources.Read(file)
	return !ok || lexer.IsGeneratedSource(src)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:        ID,
		Rule:      "naming",
		Summary:   "a role-suffixed type name declared in several packages",
		Severity:  "warning",
		Schema:    schema(),
		Needs:     syntax.CapNames,
		ReadsRepo: true,
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}

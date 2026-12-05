package typecollision

import (
	"cmp"
	"fmt"
	"go/ast"
	"go/token"
	"path"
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
	sites := collect(ctx, suffixes, allowed)
	for name, found := range collectFacts(ctx, suffixes, allowed) {
		sites[name] = append(sites[name], found...)
	}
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
	if !ast.IsExported(name) {
		return false
	}
	return slices.ContainsFunc(suffixes, func(suffix string) bool {
		return strings.HasSuffix(name, suffix) && len(name) > len(suffix)
	})
}

func collect(ctx *pass.Context, suffixes, allowed []string) map[string][]site {
	sites := map[string][]site{}
	if ctx.ProjectDir == "" || ctx.Sources == nil {
		return sites
	}
	index := ctx.GoPackages()
	for _, dir := range index.Dirs() {
		for _, file := range index.Files(dir) {
			if file.Syntax == nil || ctx.TestClassifier.IsTest(file.Path) ||
				slices.Contains(strings.Split(file.Path, "/"), "vendor") ||
				isGenerated(ctx, file.Path) {
				continue
			}
			for _, typed := range typeSpecs(file.Syntax) {
				name := typed.Name.Name
				if !isQualified(name, suffixes) || slices.Contains(allowed, name) {
					continue
				}
				sites[name] = append(sites[name], site{
					file: file.Path, dir: path.Dir(file.Path),
					line: index.FileSet().Position(typed.Pos()).Line,
				})
			}
		}
	}
	return sites
}

func typeSpecs(file *ast.File) []*ast.TypeSpec {
	var specs []*ast.TypeSpec
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.TYPE {
			continue
		}
		for _, spec := range gen.Specs {
			if typed, isType := spec.(*ast.TypeSpec); isType && !typed.Assign.IsValid() {
				specs = append(specs, typed)
			}
		}
	}
	return specs
}

func isGenerated(ctx *pass.Context, file string) bool {
	src, ok := ctx.Sources.Read(file)
	return !ok || lexer.IsGeneratedSource(src)
}

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "naming",
		Summary:  "a role-suffixed type name declared in several packages",
		Severity: "warning",
		Schema:   schema(),
		Needs:    syntax.CapNames,
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}

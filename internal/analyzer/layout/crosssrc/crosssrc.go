package crosssrc

import (
	"errors"
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/commit/movepurity/dartsrc"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID            = "cross-package-src"
	paramPackages = "packages"
)

type Analyzer struct {
	reporter finding.Reporter
}

func NewAnalyzer() *Analyzer {
	return &Analyzer{reporter: finding.NewReporter(ID, finding.SeverityWarning, finding.CatAST)}
}

type workspace struct {
	packages map[string]bool
	owners   map[string]string
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Sources == nil {
		return nil
	}
	cfg, _ := schema().Decode(ctx.Params(ID))
	eligible := pass.ExtensionFilter(ctx, ID, cfg.extensions)
	var scoped []pass.FileChange
	directives := map[string][]syntax.Import{}
	langs := map[string]language.ID{}
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if eligible(fc) && (len(file.Imports) > 0 || len(file.Exports) > 0) {
			scoped = append(scoped, fc)
			langs[fc.Path] = file.Language
			directives[fc.Path] = append(slices.Clone(file.Imports), file.Exports...)
		}
		return nil
	})
	if len(scoped) == 0 {
		return nil
	}
	space := discover(ctx, cfg.packages)
	var findings []finding.Finding
	for _, fc := range scoped {
		owner := space.ownerOf(fc.Path)
		for _, directive := range directives[fc.Path] {
			uri := strings.Trim(directive.Literal, `'"`)
			target, isInternal := internalOf(langs[fc.Path], uri)
			if strings.HasPrefix(uri, ".") && langs[fc.Path] != language.Python {
				target, isInternal = space.relativeInternal(fc.Path, uri)
			}
			if !isInternal || target == owner || !space.packages[target] {
				continue
			}
			findings = append(findings, analyzer.reporter.At(
				fc.Path, directive.Line,
				fmt.Sprintf("imports %s, an internal of workspace package %s", uri, target),
				"import the package's public library instead",
			))
		}
	}
	return findings
}

func internalOf(lang language.ID, uri string) (string, bool) {
	if isScript(lang) {
		return scriptInternalOf(lang, uri)
	}
	rest, isPackage := strings.CutPrefix(uri, "package:")
	if !isPackage {
		return "", false
	}
	name, tail, found := strings.Cut(rest, "/")
	return name, found && strings.HasPrefix("/"+tail, "/src/")
}

func discover(ctx *pass.Context, listed []string) workspace {
	var pubspecs []string
	ctx.Sources.Walk(func(file, _ string) bool {
		if path.Base(file) == "pubspec.yaml" {
			pubspecs = append(pubspecs, file)
		}
		return true
	})
	read := func(file string) (string, error) {
		content, ok := ctx.Sources.Read(file)
		if !ok {
			return "", errors.New("file unreadable")
		}
		return string(content), nil
	}
	roots := dartsrc.BuildRoots(pubspecs, read)
	space := workspace{packages: map[string]bool{}, owners: map[string]string{}}
	for name, dir := range roots {
		space.packages[name] = true
		if dir != "" {
			space.owners[dir] = name
		}
	}
	discoverScript(ctx.Sources, space)
	if len(listed) > 0 {
		space.packages = map[string]bool{}
		for _, name := range listed {
			space.packages[name] = true
		}
	}
	return space
}

func (space workspace) ownerOf(file string) string {
	name, _ := space.ownerDir(file)
	return name
}

func (space workspace) ownerDir(file string) (name, root string) {
	for dir := path.Dir(file); ; dir = path.Dir(dir) {
		if owner, found := space.owners[dir]; found {
			return owner, dir
		}
		if dir == "." || dir == "/" {
			return "", ""
		}
	}
}

const needs = syntax.CapImports

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "dart-placement",
		Summary:  "an import of another workspace package's internals",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Python, language.TypeScript, language.JavaScript, language.Svelte,
			language.Dart,
		},
	}
}

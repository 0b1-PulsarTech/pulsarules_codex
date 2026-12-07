package packagevar

import (
	"go/ast"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/declaration/singleuse"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/goast"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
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
	return append(analyzer.analyzeGo(ctx), analyzer.analyzeFacts(ctx)...)
}

func (analyzer *Analyzer) analyzeFacts(ctx *pass.Context) []finding.Finding {
	return ctx.EachUnit(syntax.CapDeclarations|syntax.CapComments,
		func(fc pass.FileChange, file *syntax.File) []finding.Finding {
			var findings []finding.Finding
			spec := language.ForExtension(fc.Extension).Comments
			for _, decl := range file.Declarations {
				if fc.Generated || !isMutableState(decl) || isFrameworkExport(fc.Path, file, decl) {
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
				hit := analyzer.reporter.At(
					fc.Path, decl.Line,
					"top-level "+kindWord(file.Language, decl.Kind)+" "+decl.Name,
					"make it const, move the state into a constructor-built object, or mark "+
						"process-lifetime state with pulsarules:process-lifetime <reason>",
				)
				hit.Symbol = decl.Name
				findings = append(findings, hit)
			}
			return findings
		})
}

func kindWord(lang language.ID, kind string) string {
	if kind != "final" {
		return kind
	}
	// Only Dart has a final keyword; elsewhere a binding fixes the name, not the value.
	if lang == language.Python {
		return "constant"
	}
	if lang == language.Dart {
		return kind
	}
	return "const"
}

func isMutableState(decl syntax.Declaration) bool {
	if decl.Kind == "final" {
		return decl.Init == "call" || decl.Init == "composite"
	}
	return decl.Kind == "var"
}

func isFrameworkExport(file string, unit *syntax.File, decl syntax.Declaration) bool {
	if decl.Private {
		return false
	}
	slashed := filepath.ToSlash(file)
	base := path.Base(slashed)
	switch {
	case strings.HasPrefix(base, "+"):
		// A SvelteKit route module exports values the framework reads by name, as go:embed pins a var.
		return true
	case isKitHooksFile(slashed):
		return true
	case unit.Language == language.Svelte && decl.Ctor == "Symbol":
		// A context key crosses components only as an export of the module script.
		return true
	}
	// Svelte shares reactive state across components only as a rune exported from a .svelte module.
	isRuneModule := strings.HasSuffix(base, ".svelte.ts") || strings.HasSuffix(base, ".svelte.js")
	return isRuneModule && len(unit.Declarations) == 1
}

func isKitHooksFile(file string) bool {
	hooks := []string{
		"hooks.ts", "hooks.js", "hooks.client.ts", "hooks.client.js",
		"hooks.server.ts", "hooks.server.js",
	}
	return path.Base(path.Dir(file)) == "src" && slices.Contains(hooks, path.Base(file))
}

func (analyzer *Analyzer) analyzeGo(ctx *pass.Context) []finding.Finding {
	dirScans := scanDirs(ctx)
	return ctx.EachGoFile(func(fc pass.FileChange, file *ast.File) []finding.Finding {
		dir := dirOf(fc.Path)
		if fc.Generated || !gomod.IsPackageDir(dir) {
			return nil
		}
		siblings := dirScans.dirs[pkgKey{dir: dir, pkg: file.Name.Name}]
		imports := goast.AllImportNames(file)
		scan := fileScan{
			fset:     ctx.ASTCache.FileSet(),
			path:     fc.Path,
			file:     file,
			reporter: analyzer.reporter,
			imports:  imports,
			types:    siblings.types,
			errFuncs: siblings.errFuncs,
			embeds:   embedGroups(file),
			enums:    enumNames(file, imports, siblings.consts),
		}
		if isTestFile(fc.Path) {
			scan.assigned = dirScans.assigned[pkgKey{dir: dir, pkg: file.Name.Name}]
		}
		return scan.run()
	})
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

func isTestFile(file string) bool { return strings.HasSuffix(file, "_test.go") }

func dirOf(file string) string { return path.Dir(filepath.ToSlash(file)) }

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID: ID, Rule: "code-smells", Needs: syntax.CapDeclarations | syntax.CapComments,
		Summary:  "a package-level var outside the exempt set",
		Severity: "warning",
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
	}
}

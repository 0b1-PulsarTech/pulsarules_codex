package arch

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	PackageBoundaryID = "arch-boundary"
	ImportCycleID     = "import-cycle"
)

func resolveModuleOrFindings(
	reporter finding.Reporter,
	module pass.Module,
) (string, []finding.Finding) {
	if module.Err == nil {
		return module.Path, nil
	}
	// A missing go.mod means no Go project here; any other failure must surface as a finding.
	if errors.Is(module.Err, fs.ErrNotExist) {
		return "", nil
	}
	return "", []finding.Finding{reporter.New(
		fmt.Sprintf("cannot determine the project's module path: %s", module.Err),
	)}
}

func loadGraph(
	ctx *pass.Context, reporter finding.Reporter,
) (graph importGraph, modulePath string, findings []finding.Finding) {
	modulePath, findings = resolveModuleOrFindings(reporter, ctx.GoModule())
	graph = newImportGraph()
	if ctx.Syntax == nil && ctx.RepoSyntax == nil {
		return graph, modulePath, findings
	}
	if modulePath != "" {
		addGoEdges(ctx, &graph, modulePath)
	}
	addDartEdges(ctx, &graph)
	addScriptEdges(ctx, &graph)
	return graph, modulePath, findings
}

type PackageBoundaryAnalyzer struct {
	reporter finding.Reporter
}

func NewPackageBoundaryAnalyzer() *PackageBoundaryAnalyzer {
	return &PackageBoundaryAnalyzer{
		reporter: finding.NewReporter(PackageBoundaryID, finding.SeverityError, finding.CatArch),
	}
}

func (analyzer *PackageBoundaryAnalyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.ProjectDir == "" || ctx.Sources == nil {
		return nil
	}

	graph, modulePath, findings := loadGraph(ctx, analyzer.reporter)

	for _, found := range checkBoundaries(graph, modulePath) {
		findings = append(findings, analyzer.reporter.At(
			found.site.file,
			found.site.line,
			found.message,
			"invert the dependency or move the import to the correct layer",
		))
	}
	return findings
}

type ImportCycleAnalyzer struct {
	reporter finding.Reporter
}

func NewImportCycleAnalyzer() *ImportCycleAnalyzer {
	return &ImportCycleAnalyzer{
		reporter: finding.NewReporter(ImportCycleID, finding.SeverityError, finding.CatArch),
	}
}

func (analyzer *ImportCycleAnalyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.ProjectDir == "" || ctx.Sources == nil {
		return nil
	}

	graph, modulePath, findings := loadGraph(ctx, analyzer.reporter)
	cycles := findCycles(graph.runtimeDeps())

	for _, cycle := range cycles {
		var builder strings.Builder
		for hop, pkg := range cycle {
			if hop > 0 {
				builder.WriteString(" → ")
			}
			builder.WriteString(stripModule(pkg, modulePath))
		}
		path := builder.String()
		findings = append(findings, analyzer.reporter.At(
			".",
			0,
			fmt.Sprintf("import cycle: %s", path),
			cycleHint(cycle),
		))
	}
	return findings
}

func cycleHint(cycle []string) string {
	// Script and Dart graphs hold files, so a source extension marks a file cycle.
	if len(cycle) > 0 && language.ForExtension(path.Ext(cycle[0])).ID != "" {
		return "break the cycle between the files"
	}
	return "extract the shared dependency into a new package"
}

func DescribeBoundary() pass.Descriptor {
	return pass.Descriptor{
		ID: PackageBoundaryID, Rule: "dependency-rule",
		Needs: dartNeeds, Languages: language.ScriptLanguages(),
		Summary:   "an inner-layer package importing an outer-layer one",
		Severity:  "error",
		ReadsRepo: true,
	}
}

func DescribeCycle() pass.Descriptor {
	return pass.Descriptor{
		ID: ImportCycleID, Rule: "module-boundaries",
		Needs: dartNeeds, Languages: language.ScriptLanguages(),
		Summary:   "a cycle among the project's packages",
		Severity:  "error",
		ReadsRepo: true,
	}
}

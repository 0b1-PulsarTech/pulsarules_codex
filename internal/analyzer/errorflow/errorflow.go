package errorflow

import (
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/errorflow/errortypes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	ID         = "error-flow"
	configFile = ".pulsarules.yaml"
)

const (
	paramEdges      = "edges"
	paramDomainRoot = "domain_root"
	paramAllowTags  = "allow_tags"
	paramNeverThrow = "never_throw"
)

type Analyzer struct {
	reporters reporters
}

type reporters struct {
	throw, rethrow, catch, matcher, result, edge finding.Reporter
}

func NewAnalyzer() *Analyzer {
	const (
		throwID   = ID + "/throw"
		rethrowID = ID + "/rethrow"
		catchID   = ID + "/catch"
		matcherID = ID + "/matcher"
		resultID  = ID + "/result"
		edgeID    = ID + "/edge"
	)

	newReporter := func(id string) finding.Reporter {
		return finding.NewReporter(id, finding.SeverityWarning, finding.CatAST)
	}
	return &Analyzer{reporters: reporters{
		throw:   newReporter(throwID),
		rethrow: newReporter(rethrowID),
		catch:   newReporter(catchID),
		matcher: newReporter(matcherID),
		result:  newReporter(resultID),
		edge:    newReporter(edgeID),
	}}
}

type scoped struct {
	fc   pass.FileChange
	file *syntax.File
}

type settings struct {
	edges      map[string]bool
	domain     map[string]bool
	allowTags  []string
	neverThrow map[string]bool
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	_, throwModel := ctx.Params(ID)[paramEdges]
	opts, _ := schema().Decode(ctx.Params(ID))
	eligible := pass.ExtensionFilter(ctx, ID, opts.extensions)
	var files []scoped
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if eligible(fc) && !fc.Generated {
			files = append(files, scoped{fc: fc.WithTestSupport(opts.testSupport), file: file})
		}
		return nil
	})
	if !throwModel {
		return analyzer.goPanics(ctx, files, opts.allowTags)
	}
	edges, problems := parseEdges(opts.edges)
	syntaxFiles := make([]*syntax.File, 0, len(files))
	for _, item := range files {
		syntaxFiles = append(syntaxFiles, item.file)
	}
	cfg := settings{
		edges:      edges,
		domain:     errortypes.DomainNames(syntaxFiles, opts.domainRoot),
		allowTags:  opts.allowTags,
		neverThrow: set(opts.neverThrow),
	}
	findings := analyzer.edgeProblems(problems)
	for _, item := range files {
		findings = append(findings, analyzer.checkFile(ctx, item, cfg)...)
	}
	return append(findings, analyzer.staleEdges(ctx, files, cfg)...)
}

func (analyzer *Analyzer) goPanics(
	ctx *pass.Context, files []scoped, allowTags []string,
) []finding.Finding {
	var findings []finding.Finding
	for _, item := range files {
		if item.fc.IsTest || item.file.Entry {
			continue
		}
		path := slashPath(item.fc)
		lines := sourceLines(ctx, path)
		for _, thrown := range item.file.Throws {
			if thrown.Kind == syntax.ThrowPanic && !thrown.Sanctioned &&
				!isTagged(lines, thrown.Line, allowTags) {
				findings = append(findings, analyzer.checkThrow(path, lines, thrown, settings{})...)
			}
		}
	}
	return findings
}

func (analyzer *Analyzer) edgeProblems(problems []string) []finding.Finding {
	findings := make([]finding.Finding, 0, len(problems))
	for _, problem := range problems {
		findings = append(findings, analyzer.reporters.edge.At(
			configFile, 0, problem, "write the entry as \"<path>  # edge: <why>\"",
		))
	}
	return findings
}

func set(values []string) map[string]bool {
	out := make(map[string]bool, len(values))
	for _, value := range values {
		out[value] = true
	}
	return out
}

func slashPath(fc pass.FileChange) string { return filepath.ToSlash(fc.Path) }

const needs = syntax.CapThrows

func Describe() pass.Descriptor {
	return pass.Descriptor{
		ID:       ID,
		Rule:     "dart-errors",
		Summary:  "a throw, catch or result shape that breaks the error model",
		Severity: "warning",
		Schema:   schema(),
		Needs:    needs,
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python, language.Go,
		},
	}
}

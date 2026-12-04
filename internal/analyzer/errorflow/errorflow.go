package errorflow

import (
	"path/filepath"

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
	params := ctx.Params(ID)
	if _, configured := params[paramEdges]; !configured {
		return nil
	}
	eligible := pass.ExtensionFilter(ctx, ID, []string{".dart", ".ts", ".js", ".svelte", ".py"})
	var files []scoped
	ctx.EachUnit(needs, func(fc pass.FileChange, file *syntax.File) []finding.Finding {
		if eligible(fc) && !fc.Generated {
			files = append(files, scoped{fc: fc, file: file})
		}
		return nil
	})
	edges, problems := parseEdges(params.Strings(paramEdges, nil))
	cfg := settings{
		edges:  edges,
		domain: domainNames(files, params.String(paramDomainRoot, "DomainError")),
		allowTags: params.Strings(paramAllowTags, []string{
			"// panic:", "// framework:", "# panic:", "# framework:",
		}),
		neverThrow: set(params.Strings(paramNeverThrow, nil)),
	}
	findings := analyzer.edgeProblems(problems)
	for _, item := range files {
		findings = append(findings, analyzer.checkFile(ctx, item, cfg)...)
	}
	return append(findings, analyzer.staleEdges(ctx, files, cfg)...)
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
		ID:    ID,
		Rule:  "dart-errors",
		Needs: needs,
		Languages: []language.ID{
			language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
			language.Python,
		},
		Params: []string{
			paramEdges, paramDomainRoot, paramAllowTags, paramNeverThrow, pass.ParamExtensions,
		},
	}
}

package gosyntax

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/comparisons"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/deferredcommits"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/earlyuses"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/errortexts"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/holds"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/iftrees"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/lifetimes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/lockedcalls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/maploops"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/names"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/nilguards"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/panics"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/pkgvars"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/scopes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/sends"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/settings"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/shapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/signatures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/twins"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/typeescapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/typeflows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/valuedecls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/waivers"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/workspace/gomod"
)

type Provider struct {
	cache *astcache.Cache
}

func New(cache *astcache.Cache) *Provider {
	return &Provider{cache: cache}
}

func (provider *Provider) Languages() []language.ID { return []language.ID{language.Go} }

func (provider *Provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	// An unreadable go.mod empties the import data; arch-boundary reports it off commit scope.
	modulePath := corpus.Module()
	summaries := make(map[string]*syntax.File, len(corpus.Sources))
	loops := maploops.BuildPackages(corpus, provider.cache.Get)
	packages := pkgvars.BuildPackages(corpus, provider.cache.Get)
	values := valuedecls.NewIndex(corpus, provider.cache.Get, provider.cache.FileSet())
	for _, source := range corpus.Sources {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return summaries, fmt.Errorf("summarize go sources: %w", ctxErr)
		}
		if len(source.Content) == 0 && corpus.Read != nil {
			source.Content, _ = corpus.Read(source.Path)
		}
		summary := provider.summarizeSource(source, modulePath)
		loops.Fill(
			summary, provider.cache.FileSet(), source.Path, provider.cache.Get(source.Path),
		)
		packages.Fill(
			summary, provider.cache.FileSet(), source.Path, provider.cache.Get(source.Path),
		)
		values.Fill(summary, source.Path, provider.cache.Get(source.Path))
		summaries[source.Path] = summary
	}
	return summaries, nil
}

func (provider *Provider) summarizeSource(
	source syntax.Source,
	modulePath string,
) *syntax.File {
	file := provider.cache.Get(source.Path)
	if file == nil {
		return headerSummary(source, modulePath, provider.parseError(source.Path))
	}
	return summarizeFile(provider.cache.FileSet(), source, file, modulePath)
}

func (provider *Provider) parseError(path string) string {
	if err := provider.cache.Err(path); err != nil {
		return err.Error()
	}
	return "file has no syntax tree"
}

func summarizeFile(
	fset *token.FileSet,
	source syntax.Source,
	file *ast.File,
	modulePath string,
) *syntax.File {
	const caps = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames | syntax.CapDocs |
		syntax.CapImports | calls.Caps | signatures.Caps | fingerprint.Caps |
		names.Caps | sends.Caps | syntax.CapConstants | syntax.CapThrows |
		shapes.Caps | typeflows.Caps | typeescapes.Caps | lifetimes.Caps |
		scopes.Caps | comparisons.Caps | syntax.CapHeader | deferredcommits.Caps | errortexts.Caps |
		settings.Caps | nilguards.Caps | lockedcalls.Caps | holds.Caps | twins.Caps |
		earlyuses.Caps
	pkgPath := packagePath(modulePath, source.Path)
	funcs := functions(fset, file)
	fingerprint.Annotate(fset, file, funcs)
	called := calls.Collect(fset, file)
	summary := &syntax.File{
		Front:         "go/ast",
		Caps:          caps,
		Package:       file.Name.Name,
		PackagePath:   pkgPath,
		Entry:         file.Name.Name == "main",
		WithoutLogic:  len(funcs) == 0,
		Functions:     funcs,
		Signatures:    signatures.Collect(fset, file, funcs),
		Contracts:     signatures.Contracts(fset, file),
		Closures:      signatures.Closures(fset, file),
		Calls:         called.Calls,
		Constructions: called.Constructions,
		Escapes:       called.Escapes,
		Refs:          called.Refs,
		Fields:        called.Fields,
		Sends:         sends.Collect(fset, file),
		Blocks:        blocks(fset, file),
		Elses:         elses(fset, file),
		Ifs:           iftrees.Collect(fset, file),
		Waivers:       waivers.Collect(fset, file),
		Throws:        panics.Collect(fset, file),
		Numbers:       numbers(fset, file),
		Constants:     constants(file),
		Shapes:        shapes.Collect(fset, file, pkgPath),
		TypeFlows:     typeflows.Collect(fset, file, shapes.NewQualifier(file, pkgPath)),
		TypeEscapes:   typeescapes.Collect(fset, file),
		Lifetimes:     lifetimes.Collect(fset, file),
		Scopes:        scopes.Collect(fset, file),
		Comparisons:   comparisons.Collect(fset, file),
		Names:         names.Collect(fset, file),
		DocSites:      docSites(fset, source, file),
		BuildIgnored:  gomod.IsBuildIgnored(file),
	}
	earlyuses.Outcomes(fset, file, funcs)
	summary.Imports, summary.ImportGroups = imports(fset, file, modulePath)
	summary.DeferredCommits = deferredcommits.Collect(fset, file)
	summary.ErrorTexts = errortexts.Collect(fset, file)
	summary.Settings = settings.Collect(fset, file)
	summary.NilGuards = nilguards.Collect(fset, file)
	summary.LockedCalls = lockedcalls.Collect(fset, file)
	summary.Holds = holds.Collect(fset, file)
	summary.EarlyUses = earlyuses.Collect(fset, file)
	summary.Twins = twins.Collect(fset, file)
	return summary
}

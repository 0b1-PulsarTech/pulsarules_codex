package gosyntax

import (
	"context"
	"fmt"
	"go/ast"
	"go/token"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/astcache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/names"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/panics"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/sends"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/shapes"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/signatures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/gosyntax/typeflows"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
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
	for _, source := range corpus.Sources {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return summaries, fmt.Errorf("summarize go sources: %w", ctxErr)
		}
		summaries[source.Path] = provider.summarizeSource(source, modulePath)
	}
	return summaries, nil
}

func (provider *Provider) summarizeSource(
	source syntax.Source,
	modulePath string,
) *syntax.File {
	file := provider.cache.Get(source.Path)
	if file == nil {
		return &syntax.File{ParseError: provider.parseError(source.Path)}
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
		shapes.Caps | typeflows.Caps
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
		Closures:      signatures.Closures(fset, file),
		Calls:         called.Calls,
		Constructions: called.Constructions,
		Escapes:       called.Escapes,
		Refs:          called.Refs,
		Fields:        called.Fields,
		Sends:         sends.Collect(fset, file),
		Blocks:        blocks(fset, file),
		Elses:         elses(fset, file),
		Throws:        panics.Collect(fset, file),
		Numbers:       numbers(fset, file),
		Constants:     constants(file),
		Shapes:        shapes.Collect(fset, file, pkgPath),
		TypeFlows:     typeflows.Collect(fset, file, shapes.NewQualifier(file, pkgPath)),
		Names:         names.Collect(fset, file),
		DocSites:      docSites(fset, source, file),
	}
	summary.Imports, summary.ImportGroups = imports(fset, file, modulePath)
	return summary
}

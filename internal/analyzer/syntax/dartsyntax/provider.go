package dartsyntax

import (
	"context"
	"fmt"
	"path"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/calls"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/fingerprint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/facts/signatures"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/dartsyntax/helperbin"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

var _ summarycache.KeyedProvider = (*Provider)(nil)

type Provider struct{ helper *helperbin.Locator }

func New() *Provider {
	const helperRoot = "helper"
	return &Provider{helper: helperbin.NewLocator(helperFS, helperRoot)}
}

func (provider *Provider) Languages() []language.ID { return []language.ID{language.Dart} }

func (provider *Provider) SummaryInputs(corpus syntax.Corpus) func(path string) string {
	known := map[string]pubspec{}
	return func(file string) string {
		if corpus.Read == nil {
			return ""
		}
		owner := ownerOf(path.Dir(file), corpus.Read, known)
		return fmt.Sprintf("%q %q", owner.name, owner.dir)
	}
}

func (provider *Provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	requests := withPackages(collectRequests(corpus.Sources), corpus.Read)
	if len(requests) == 0 {
		return map[string]*syntax.File{}, nil
	}
	// Located once up front, so a missing SDK comes back as it is and no batch runs.
	if _, err := provider.helper.Exe(ctx); err != nil {
		return nil, err
	}
	files, err := summarizeBatches(ctx, requests,
		func(ctx context.Context, part []request) (map[string]*syntax.File, error) {
			return summarizeWith(ctx, part, provider.helper.Exe)
		})
	stamp(files)
	return files, err
}

func stamp(files map[string]*syntax.File) {
	const caps = syntax.CapFunctions | syntax.CapParams | syntax.CapParamFlags | syntax.CapBlocks |
		syntax.CapElseAfterExit | syntax.CapElseBodyExit | syntax.CapNumbers | syntax.CapNames |
		syntax.CapDocs | syntax.CapImports | syntax.CapThrows | syntax.CapComparisons |
		syntax.CapDeclarations | syntax.CapNameRoles | syntax.CapTypeDerived | syntax.CapFields |
		syntax.CapScopes | syntax.CapConstants | syntax.CapShapes | syntax.CapTypeFlows |
		syntax.CapTypeEscapes | syntax.CapUnorderedLoops | syntax.CapErrorTexts |
		syntax.CapMarkup | syntax.CapSwallows | syntax.CapSettings | syntax.CapNilGuards |
		syntax.CapSelfPairs | syntax.CapHolds | syntax.CapTwins | calls.Caps | signatures.Caps | fingerprint.Caps
	for path, file := range files {
		file.Front = "dart-analyzer"
		file.Caps = caps
		file.Markup = markupOf(file.Calls)
		file.Entry = syntax.InBinDir(path) || declaresMain(file)
	}
}

func declaresMain(file *syntax.File) bool {
	return slices.ContainsFunc(file.Functions, func(fn syntax.Function) bool {
		return fn.Name == "main" && fn.Kind == syntax.FuncFunction && !fn.Nested
	})
}

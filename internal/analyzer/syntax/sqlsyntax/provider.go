package sqlsyntax

import (
	"context"
	"fmt"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

const (
	frontName = "sqlscan"
	Caps      = syntax.CapStatements
)

type Provider struct{}

var _ syntax.Provider = (*Provider)(nil)

func New() *Provider { return &Provider{} }

func (provider *Provider) Languages() []language.ID {
	return []language.ID{language.SQL}
}

func (provider *Provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	summaries := make(map[string]*syntax.File, len(corpus.Sources))
	for _, source := range corpus.Sources {
		if err := ctx.Err(); err != nil {
			return summaries, fmt.Errorf("summarize sql sources: %w", err)
		}
		summaries[source.Path] = &syntax.File{
			Path:       source.Path,
			Language:   language.SQL,
			Front:      frontName,
			Caps:       Caps,
			Statements: statements(string(source.Content)),
		}
	}
	return summaries, nil
}

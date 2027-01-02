package treesyntax

import (
	"context"
	"fmt"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/sandbox"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/budget"
)

const (
	memoryCeiling = 256 << 20
	fileWall      = 10 * time.Second
)

var _ summarycache.KeyedProvider = (*Provider)(nil)

type Provider struct{ runner sandbox.Runner }

func New() *Provider { return newProvider(memoryCeiling, fileWall) }

func newProvider(memory uint64, wall time.Duration) *Provider {
	return &Provider{runner: sandbox.NewModeRunner(sandbox.ModeTree, memory, wall)}
}

func RunChild(args []string, exit func(int)) bool {
	return sandbox.ChildMode(sandbox.ModeTree, args, handleRequest, exit)
}

func (provider *Provider) Languages() []language.ID {
	return []language.ID{language.Python, language.Rust}
}

func (provider *Provider) SummaryInputs(syntax.Corpus) func(path string) string {
	return func(string) string { return "" }
}

func (provider *Provider) Summarize(
	ctx context.Context, corpus syntax.Corpus,
) (map[string]*syntax.File, error) {
	summaries := make(map[string]*syntax.File, len(corpus.Sources))
	session := provider.runner.Open()
	defer session.Close()
	for _, source := range corpus.Sources {
		summary, err := summarize(ctx, session, source)
		if err != nil {
			return summaries, fmt.Errorf("summarize tree sources: %w", err)
		}
		summaries[source.Path] = summary
	}
	return summaries, nil
}

func summarize(
	ctx context.Context, session *sandbox.Session, source syntax.Source,
) (*syntax.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("check context: %w", err)
	}
	summary := newSummary(source.Path, frontFor(source.Path))
	if reason := budget.CheckSize(string(source.Content)); reason != "" {
		summary.ParseError = reason
		return summary, nil
	}
	outcome, err := session.Do(ctx, sandbox.Request{Source: source})
	if err != nil {
		return nil, fmt.Errorf("parse in child: %w", err)
	}
	if outcome.File == nil {
		summary.ParseError, summary.IsUnread = outcome.Skip, true
		return summary, nil
	}
	return outcome.File, nil
}

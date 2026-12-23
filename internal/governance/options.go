package governance

import (
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/syntax/summarycache"
)

func (sess *Session) WithInstalledSkills(installed func(id string) bool) *Session {
	sess.installed = installed
	return sess
}

func (sess *Session) WithLinter(linter golangcilint.Selection) *Session {
	sess.linter = linter
	return sess
}

func (sess *Session) WithSummaries(store *summarycache.Store) *Session {
	plain := sess.providers
	sess.providers = func() []syntax.Provider {
		return summarycache.Wrap(plain(), store)
	}
	return sess
}

func (sess *Session) linterFor(scope Scope) golangcilint.Selection {
	linter := sess.linter
	if scope == ScopeChanged {
		linter.Extent = golangcilint.ExtentChangedPackages
	}
	return linter
}

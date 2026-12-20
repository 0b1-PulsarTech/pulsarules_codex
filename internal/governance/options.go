package governance

import "github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/golangcilint"

func (sess *Session) WithInstalledSkills(installed func(id string) bool) *Session {
	sess.installed = installed
	return sess
}

func (sess *Session) WithLinter(linter golangcilint.Selection) *Session {
	sess.linter = linter
	return sess
}

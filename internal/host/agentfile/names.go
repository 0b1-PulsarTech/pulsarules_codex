package agentfile

import (
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func knownNames(idx *knowledge.Index) []string {
	// Every name an install could have written, overlays included: nothing else is ours.
	var names []string
	if idx == nil {
		return names
	}
	for _, agent := range idx.SubagentsOrdered() {
		names = append(names, agent.ID+".md", agent.ID+".toml")
	}
	return names
}

func warnStale(idx *knowledge.Index, dir string, selected []string, rep *report.Report) {
	// A read failure only costs the warning; the install itself already succeeded.
	for _, name := range knownNames(idx) {
		if slices.Contains(selected, name) {
			continue
		}
		if _, ours, err := ownedfile.CheckStamped(filepath.Join(dir, name)); err == nil && ours {
			rep.Warn(
				"%s is owned by pulsarules but not in this selection (left by an earlier install?)",
				filepath.Join(dir, name),
			)
		}
	}
}

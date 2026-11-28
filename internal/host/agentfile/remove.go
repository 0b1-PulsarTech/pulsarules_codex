package agentfile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Remove(idx *knowledge.Index, dir string, rep *report.Report) error {
	if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	listed, err := gitignore.Entries(dir)
	if err != nil {
		return fmt.Errorf("read gitignore in %q: %w", dir, err)
	}
	ignored := slices.DeleteFunc(listed, func(name string) bool { return !isAgentFile(name) })
	var paths []string
	for _, name := range slices.Concat(knownNames(idx), ignored) {
		path := filepath.Join(dir, name)
		if slices.Contains(paths, path) {
			continue
		}
		outcome, ledger, removeErr := ownedfile.RemoveStamped(path)
		rep.Merge(ledger.Report())
		if removeErr != nil {
			return fmt.Errorf("remove subagent %q: %w", path, removeErr)
		}
		if outcome == ownedfile.Removed {
			paths = append(paths, path)
			noteRemoved(path, ledger, rep)
		}
	}
	// Every agent name we ignored goes, even for a file the user has since replaced.
	if _, err = gitignore.Remove(dir, append(ignored, selfEntry)...); err != nil {
		return fmt.Errorf("remove gitignore entries in %q: %w", dir, err)
	}
	ledger, err := ownedfile.RestoreVacated(append(paths, filepath.Join(dir, selfEntry))...)
	rep.Merge(ledger.Report())
	if err != nil {
		return fmt.Errorf("restore subagents in %q: %w", dir, err)
	}
	if err = disk.RemoveEmptyDir(dir); err != nil {
		return fmt.Errorf("remove empty agents dir: %w", err)
	}
	return nil
}

func isAgentFile(name string) bool {
	ext := filepath.Ext(name)
	return ext == ".md" || ext == ".toml"
}

func noteRemoved(path string, ledger ownedfile.Ledger, rep *report.Report) {
	// An edited file is moved aside and put back by the restore step, so it is not removed.
	if len(ledger.BackedUp) > 0 {
		rep.Note("restored your edited subagent: %s", path)
		return
	}
	rep.Note("removed subagent: %s", path)
}

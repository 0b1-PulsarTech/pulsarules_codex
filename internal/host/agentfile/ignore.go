package agentfile

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

const selfEntry = ".gitignore"

func ignore(req Request, dir string, chosen selection) error {
	// A global directory is the user's own; only a project's output is kept out of git.
	if req.Global {
		return nil
	}
	if err := pruneIgnore(dir, chosen); err != nil {
		return err
	}
	if len(chosen.written) == 0 {
		return nil
	}
	entries := append(slices.Clone(chosen.written), selfEntry)
	if err := req.Ignore.Ensure(dir, entries...); err != nil {
		return fmt.Errorf("gitignore for subagents in %q: %w", dir, err)
	}
	return nil
}

func pruneIgnore(dir string, chosen selection) error {
	// A name that is not ours on disk must not stay ignored, or git hides the user's own agent.
	var dropped []string
	for _, name := range chosen.selected {
		if slices.Contains(chosen.written, name) {
			continue
		}
		if _, ours, err := ownedfile.CheckStamped(filepath.Join(dir, name)); err == nil && !ours {
			dropped = append(dropped, name)
		}
	}
	if len(dropped) == 0 {
		return nil
	}
	listed, err := gitignore.Entries(dir)
	if err != nil {
		return fmt.Errorf("read gitignore for subagents in %q: %w", dir, err)
	}
	left := slices.DeleteFunc(listed, func(entry string) bool {
		return slices.Contains(dropped, entry) || entry == selfEntry
	})
	if len(left) == 0 && len(chosen.written) == 0 {
		dropped = append(dropped, selfEntry)
	}
	if err = gitignore.Prune(dir, dropped...); err != nil {
		return fmt.Errorf("prune gitignore for subagents in %q: %w", dir, err)
	}
	return nil
}

package agentfile

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/subagent"
)

type selection struct {
	selected []string
	written  []string
}

func Dir(root string) string { return filepath.Join(root, "agents") }

func makeDir(dir string) error {
	if err := os.MkdirAll(dir, disk.ModeDirPrivate); err != nil {
		return fmt.Errorf("create agents dir %q: %w", dir, err)
	}
	return nil
}

func Install(req Request, dest Dest, rep *report.Report) error {
	if len(req.IDs) == 0 {
		// Read-only: a shrunk selection still leaves the earlier agents active.
		warnStale(req.Index, dest.Dir, nil, rep)
		return nil
	}
	chosen, installErr := installAll(req, dest, rep)
	// Files already written are ignored even when a later one fails.
	if err := errors.Join(installErr, ignore(req, dest.Dir, chosen)); err != nil {
		return err
	}
	warnStale(req.Index, dest.Dir, chosen.selected, rep)
	warnOverride(req, dest, chosen.written, rep)
	noteLimits(dest.Host, rep)
	return nil
}

func installAll(req Request, dest Dest, rep *report.Report) (chosen selection, err error) {
	for _, id := range req.IDs {
		agent, ok := req.Index.Subagent(id)
		if !ok {
			rep.Warn("skipped subagent (unknown): %s", id)
			continue
		}
		body, renderErr := req.Renderer.RenderSubagent(req.Index, agent)
		if renderErr != nil {
			return chosen, fmt.Errorf("render subagent %q: %w", id, renderErr)
		}
		file, renderErr := subagent.RenderWith(
			dest.Host, resolved(req, dest.Host, agent), body, req.Models,
		)
		if renderErr != nil {
			return chosen, fmt.Errorf("render subagent %q for %s: %w", id, dest.Host, renderErr)
		}
		chosen.selected = append(chosen.selected, file.Name)
		wrote, writeErr := write(dest, file, rep)
		if writeErr != nil {
			return chosen, writeErr
		}
		if wrote {
			chosen.written = append(chosen.written, file.Name)
		}
	}
	return chosen, nil
}

func noteLimits(host subagent.Host, rep *report.Report) {
	switch host {
	case subagent.HostCodex:
		rep.Note(
			"codex cannot enforce tool limits on agents; the limits are stated in each prompt",
		)
	case subagent.HostCursor:
		rep.Note(
			"cursor agents inherit the session model; only read-only is enforced, and it " +
				"also blocks state-changing shell commands, so reviewers cannot build into " +
				"scratch; the planner and reproducer limits are stated in their prompts",
		)
	case subagent.HostAntigravity:
		rep.Note(
			"antigravity agents set no tools allow-list: its docs give no tool id list and a " +
				"wrong id can hang the agent; the limits are stated in each prompt",
		)
	case subagent.HostOpencode:
		rep.Note("opencode inherits the session model for agents and does not preload skills")
	}
}

func write(dest Dest, file subagent.File, rep *report.Report) (bool, error) {
	path := filepath.Join(dest.Dir, file.Name)
	id := file.Name[:len(file.Name)-len(filepath.Ext(file.Name))]
	if other := clash(dest, file.Name, id); other != "" {
		rep.Warn("skipped subagent %s: %s already defines that name", id, other)
		return false, nil
	}
	outcome, ledger, err := ownedfile.WriteStamped(
		path,
		file.Body,
		disk.ModeFilePrivate,
		makeDir,
	)
	rep.Merge(ledger.Report())
	if err != nil {
		return false, fmt.Errorf("write subagent %q: %w", path, err)
	}
	if outcome == ownedfile.Kept {
		rep.Warn(
			"left %s alone: not written by pulsarules; rename or remove it to get ours",
			path,
		)
		return false, nil
	}
	rep.Note("installed subagent: %s", path)
	return true, nil
}

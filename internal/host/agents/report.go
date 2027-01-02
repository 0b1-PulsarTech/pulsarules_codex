package agents

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ownedfile"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
)

func Install(req Request, rpt *report.Report) error {
	mainPath, isLinked, err := linkedToMain(req.Dir)
	if err != nil {
		rpt.Warn("%v; left it alone", err)
		return nil
	}
	if isLinked {
		rpt.Note("%s links to %s; run install there", FileName, mainPath)
		return nil
	}
	if target, isClaudeFile := linkedClaudeFile(req.Dir); isClaudeFile {
		warnClaudeLink(rpt, target, "install")
		return nil
	}
	path := filepath.Join(req.Dir, FileName)
	outcome, ledger, err := Write(req)
	rpt.Merge(ledger.Report())
	if errors.Is(err, ownedfile.ErrBrokenRegion) {
		warnBroken(rpt, err, "install")
		return nil
	}
	if err != nil {
		return fmt.Errorf("write agents: %w", err)
	}
	// For Claude Code the owner's own file already does the job.
	if outcome == ownedfile.Kept && req.Profile == ProfileProject {
		rpt.Note("kept your own %s", path)
		return nil
	}
	rpt.Merge(outcome.ReportWrite(path, "wrote %s"))
	if outcome == ownedfile.Kept {
		return nil
	}
	// Some hosts silently drop what follows this many bytes.
	const readLimit = 24000
	stat, err := os.Stat(path)
	if err != nil {
		return fmt.Errorf("measure agents: %w", err)
	}
	if stat.Size() > readLimit {
		rpt.Warn("%s is %d bytes; some hosts cut it after %d", path, stat.Size(), readLimit)
	}
	return nil
}

func Remove(dir string, rpt *report.Report) error {
	mainPath, isLinked, err := linkedToMain(dir)
	if err != nil {
		rpt.Warn("%v; left it alone", err)
		return nil
	}
	if isLinked {
		rpt.Note("%s links to %s; run uninstall there", FileName, mainPath)
		return nil
	}
	if target, isClaudeFile := linkedClaudeFile(dir); isClaudeFile {
		warnClaudeLink(rpt, target, "uninstall")
		return nil
	}
	path := filepath.Join(dir, FileName)
	outcome, ledger, err := ownedfile.RemoveKeeping(path, keeping(ScopeProject))
	rpt.Merge(ledger.Report())
	if errors.Is(err, ownedfile.ErrBrokenRegion) {
		warnBroken(rpt, err, "uninstall")
		return nil
	}
	if err != nil {
		return fmt.Errorf("remove agents: %w", err)
	}
	switch outcome {
	case ownedfile.Removed:
		rpt.Note("removed %s", path)
	case ownedfile.Trimmed:
		rpt.Note("kept your project section in %s", path)
	}
	return nil
}

func warnBroken(rpt *report.Report, cause error, command string) {
	region := keeping(ScopeProject).Region
	if errors.Is(cause, ownedfile.ErrBrokenTrailer) {
		region = keeping(ScopeProject).Trailer
	}
	rpt.Warn("%v; left it alone: keep one %s line and one %s line after it, then run %s again",
		cause, region.Begin, region.End, command)
}

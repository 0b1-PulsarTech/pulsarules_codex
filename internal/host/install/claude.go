package install

import (
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/vcs/gitignore"
)

type Wiring struct {
	SettingsFile string
	Ignore       gitignore.Mode
}

func Claude(
	claudeDir string, templates fs.FS, loc claude.Location, wiring Wiring,
) (report.Report, error) {
	rpt, err := installClaude(claudeDir, templates, loc, wiring)
	if err != nil {
		return rpt, fmt.Errorf("install claude: %w", err)
	}
	return rpt, nil
}

func UninstallClaude(claudeDir, settingsFile string) (report.Report, error) {
	rpt, err := uninstallClaude(claudeDir, settingsFile)
	if err != nil {
		return rpt, fmt.Errorf("uninstall claude: %w", err)
	}
	return rpt, nil
}

func installClaude(
	claudeDir string, templates fs.FS, loc claude.Location, wiring Wiring,
) (report.Report, error) {
	ledger, err := claude.InstallHook(templates, claudeDir, loc)
	if err != nil {
		return report.Report{}, fmt.Errorf("install claude hook: %w", err)
	}
	rpt := ledger.Report()
	if err = claude.WireSettings(claudeDir, wiring.SettingsFile, loc); err != nil {
		return rpt, fmt.Errorf("wire claude settings: %w", err)
	}
	if err = ensureGitignore(claudeDir, loc, wiring.Ignore); err != nil {
		return rpt, err
	}
	rpt.Note("wired hook into %s", filepath.Join(claudeDir, wiring.SettingsFile))
	return rpt, nil
}

func uninstallClaude(claudeDir, settingsFile string) (report.Report, error) {
	ledger, err := claude.UninstallHook(claudeDir)
	if err != nil {
		return report.Report{}, fmt.Errorf("uninstall claude hook: %w", err)
	}
	if _, err = gitignore.Remove(claudeDir, "/bin/", "/hooks/"); err != nil {
		return report.Report{}, fmt.Errorf("remove claude gitignore entries: %w", err)
	}
	// Settings go last: an unparseable file still leaves the rest reversed.
	changed, err := claude.UnwireSettings(claudeDir, settingsFile)
	if err != nil {
		return report.Report{}, fmt.Errorf("unwire claude settings: %w", err)
	}
	var rpt report.Report
	if changed {
		rpt.Note("removed hook wiring from %s", filepath.Join(claudeDir, settingsFile))
	}
	rpt.Merge(ledger.Report())
	return rpt, nil
}

func ensureGitignore(claudeDir string, loc claude.Location, ignore gitignore.Mode) error {
	if loc.GlobalDir != "" {
		// A user-level directory is no repository, so it gets no .gitignore from us.
		return nil
	}
	if err := ignore.Ensure(claudeDir, "/bin/", "/hooks/"); err != nil {
		return fmt.Errorf("ensure claude gitignore: %w", err)
	}
	return nil
}

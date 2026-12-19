package install

import (
	"fmt"
	"io"
	"path/filepath"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/claude"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/codex"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/selection"
)

func printHooksBlock(
	out io.Writer, cfg installConfig, targets []string, coordinator hookset.Coordinator,
) error {
	wantsCodex := slices.Contains(targets, "codex")
	// Any target set without codex keeps printing the Claude block, as it always did.
	if !wantsCodex || slices.Contains(targets, "claude") {
		loc := claude.Location{GlobalDir: cfg.claudeDir, Coordinator: coordinator}
		block, err := claude.RenderHooksBlock(loc)
		if err != nil {
			return fmt.Errorf("render hooks block: %w", err)
		}
		_, _ = out.Write(block)
	}
	if !wantsCodex {
		return nil
	}
	loc := codex.Location{}
	if cfg.global {
		loc = codex.Location{
			GlobalDir:  cfg.codexDir,
			UserSkills: filepath.Join(cfg.absBase, codex.SkillsDir),
		}
	}
	block, err := codex.RenderHooksBlock(loc)
	if err != nil {
		return fmt.Errorf("render codex hooks block: %w", err)
	}
	_, _ = out.Write(block)
	return nil
}

func printWarning(out io.Writer, label string, err error) {
	_, _ = fmt.Fprintf(out, "warning: %s: %s\n", label, printable.Line(err.Error()))
}

func printDependencyPulls(out io.Writer, pulled []selection.DependencyPull) {
	for _, dep := range pulled {
		_, _ = fmt.Fprintf(
			out,
			"pulled in by dependency: %s (required by %s)\n",
			printable.Line(dep.Skill),
			printable.Line(dep.RequiredBy),
		)
	}
}

func printWarnings(out io.Writer, lines []string) {
	for _, line := range lines {
		_, _ = fmt.Fprintf(out, "warning: %s\n", printable.Line(line))
	}
}

func printSkippedSubagents(out io.Writer, skipped []string) {
	for _, line := range skipped {
		_, _ = fmt.Fprintln(out, printable.Line(line))
	}
}

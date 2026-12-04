package command

import (
	"os/exec"
	"slices"
	"time"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/pass"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

const (
	ID = "delegated-command"

	ruffFormat = "ruff-check-json"
	ruffID     = "ruff"

	commandTimeout = 5 * time.Minute

	MaxOutputBytes = 32 << 20
)

type Analyzer struct {
	index *knowledge.Index
}

func NewAnalyzer(index *knowledge.Index) *Analyzer {
	return &Analyzer{index: index}
}

func (analyzer *Analyzer) Analyze(ctx *pass.Context) []finding.Finding {
	if ctx.Config == nil {
		return nil
	}
	defaults := slices.DeleteFunc(
		builtinEntries(ctx.Config, ctx.ChangedFiles),
		func(entry pass.DelegatedCommand) bool {
			_, err := exec.LookPath(entry.Run[0])
			return err != nil
		},
	)
	entries := slices.Concat(ctx.Config.Delegated, defaults)
	if len(entries) == 0 {
		return nil
	}
	var findings []finding.Finding
	listed := listingOf(ctx.Sources)
	for _, entry := range entries {
		findings = append(findings, analyzer.runEntry(ctx.ProjectDir, listed, entry)...)
	}
	return findings
}

func builtinEntries(cfg *pass.AnalysisConfig, changed []pass.FileChange) []pass.DelegatedCommand {
	// Like golangci-lint for Go: on by default, silent when the tool is absent.
	isPython := func(file pass.FileChange) bool { return file.Extension == ".py" && !file.Deleted }
	if cfg == nil || !cfg.Enabled(ruffID) || !slices.ContainsFunc(changed, isPython) {
		return nil
	}
	own := func(entry pass.DelegatedCommand) bool { return entry.Format == ruffFormat }
	if slices.ContainsFunc(cfg.Delegated, own) {
		return nil
	}
	return []pass.DelegatedCommand{{
		ID: ruffID, Format: ruffFormat, Run: []string{ruffID, "check", "--output-format=json", "."},
	}}
}

func DefaultIDs() []string {
	return []string{ruffID}
}

func Describe() pass.Descriptor {
	return pass.Descriptor{ID: ID}
}

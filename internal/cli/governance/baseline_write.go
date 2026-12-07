package governance

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

func (cmd *Command) applyRequested() bool {
	isApply, err := cmd.Enabled()
	return err == nil && isApply
}

func (cmd *Command) writeBaseline(out io.Writer, root string, report findings.Report) error {
	if !cmd.complete() {
		return fmt.Errorf(
			"%w: --baseline write needs a full run: --all-files, --scope full, no --changed-lines",
			command.ErrUsage,
		)
	}
	file, _, err := cmd.loadBaseline(root)
	if err != nil {
		return err
	}
	verdict := baseline.Judge(file.Entries, report.Findings, baseline.NewDirSource(root))
	next := verdict.Kept
	if cmd.baseline.includeNew {
		next = slices.Concat(next, verdict.Added)
	}
	_, _ = fmt.Fprintf(
		out, "baseline: plan for %s: keep %d, drop %d stale, add %d new\n",
		cmd.baseline.file, len(verdict.Kept), len(verdict.Stale), len(next)-len(verdict.Kept),
	)
	if cmd.applyRequested() {
		if err = cmd.persist(out, root, next); err != nil {
			return err
		}
	}
	if !cmd.applyRequested() {
		_, _ = fmt.Fprintln(out, "baseline: dry run, nothing written; pass --apply to write")
	}
	if len(verdict.New) > 0 && !cmd.baseline.includeNew {
		_, _ = fmt.Fprintf(
			out,
			"baseline: refusing to grow: %d new findings are not recorded; pass --include-new\n",
			len(verdict.New),
		)
		return command.ErrFindings
	}
	return nil
}

func (cmd *Command) persist(out io.Writer, root string, entries []baseline.Entry) error {
	encoded, err := baseline.Encode(entries)
	if err != nil {
		return err
	}
	const filePerm = 0o644
	if err = os.WriteFile(cmd.baselinePath(root), encoded, filePerm); err != nil {
		return fmt.Errorf("write baseline: %w", err)
	}
	_, _ = fmt.Fprintf(out, "baseline: wrote %s (%d entries)\n", cmd.baseline.file, len(entries))
	return nil
}

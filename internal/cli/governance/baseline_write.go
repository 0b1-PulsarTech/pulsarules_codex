package governance

import (
	"fmt"
	"io"
	"os"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/disk"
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
	// A file that was not read would look resolved, and its entry would be dropped.
	if len(report.Gaps) > 0 {
		writeNotRun(out, report)
		return fmt.Errorf(
			"%w: --baseline write: part of the change was not checked, nothing written",
			command.ErrUnjudged,
		)
	}
	file, found, err := cmd.loadBaseline(root)
	if err != nil {
		return err
	}
	verdict := baseline.Judge(
		file.Entries,
		report.Findings,
		baseline.NewDirSource(root, report.Staged),
	)
	if found && len(verdict.New) > 0 && !cmd.baseline.includeNew {
		_, _ = fmt.Fprintf(
			out,
			"baseline: refusing to grow: %d new findings are not recorded, nothing written; "+
				"pass --include-new\n",
			len(verdict.New),
		)
		return command.ErrFindings
	}
	next := slices.Concat(verdict.Kept, verdict.Added)
	cmd.printPlan(out, found, verdict, len(next))
	if !cmd.applyRequested() {
		_, _ = fmt.Fprintln(out, "baseline: dry run, nothing written; pass --apply to write")
		return nil
	}
	return cmd.persist(out, root, next)
}

func (cmd *Command) printPlan(out io.Writer, found bool, verdict baseline.Verdict, total int) {
	if !found {
		_, _ = fmt.Fprintf(out, "baseline: plan for %s: create with %d entries\n",
			cmd.baseline.file, total)
		return
	}
	_, _ = fmt.Fprintf(
		out, "baseline: plan for %s: keep %d, drop %d stale, add %d new\n",
		cmd.baseline.file, len(verdict.Kept), len(verdict.Stale), len(verdict.Added),
	)
}

func (cmd *Command) persist(out io.Writer, root string, entries []baseline.Entry) error {
	encoded, err := baseline.Encode(entries)
	if err != nil {
		return err
	}
	if err = os.WriteFile(cmd.baselinePath(root), encoded, disk.ModeFilePrivate); err != nil {
		return fmt.Errorf("write baseline: %w", err)
	}
	_, _ = fmt.Fprintf(out, "baseline: wrote %s (%d entries)\n", cmd.baseline.file, len(entries))
	return nil
}

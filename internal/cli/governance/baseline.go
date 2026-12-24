package governance

import (
	"cmp"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/delegation/overlap"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/baseline"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

const (
	baselineUse    = "use"
	baselineWrite  = "write"
	baselineIgnore = "ignore"
)

type baselineOpts struct {
	mode       string
	file       string
	includeNew bool
	// Where the judged files are read when that is not the root holding the baseline.
	tree string
}

func (cmd *Command) bindBaseline(fs *flag.FlagSet) {
	fs.StringVar(
		&cmd.baseline.mode,
		"baseline",
		baselineUse,
		"known-findings baseline (`use|write|ignore`): use hides baselined findings, "+
			"write plans a baseline update (needs --all-files; --apply writes it), "+
			"ignore reports everything",
	)
	fs.StringVar(
		&cmd.baseline.file,
		"baseline-file",
		baseline.DefaultName,
		"baseline `FILE` relative to the project root",
	)
	fs.BoolVar(
		&cmd.baseline.includeNew,
		"include-new",
		false,
		"with --baseline write, also record findings the baseline does not know yet",
	)
	cmd.BindApply(fs)
}

func (cmd *Command) checkBaseline() error {
	switch cmd.baseline.mode {
	case baselineUse, baselineIgnore, baselineWrite, "":
	default:
		return fmt.Errorf("%w: invalid --baseline %q", command.ErrUsage, cmd.baseline.mode)
	}
	if _, err := cmd.Enabled(); err != nil {
		return err
	}
	if cmd.baseline.mode == baselineWrite && len(cmd.modules) > 0 {
		return fmt.Errorf(
			"%w: --baseline write records the whole project, not --module",
			command.ErrUsage,
		)
	}
	if cmd.baseline.mode != baselineWrite && cmd.applyRequested() {
		return fmt.Errorf("%w: --apply only applies to --baseline write", command.ErrUsage)
	}
	return nil
}

func (cmd *Command) complete() bool {
	return cmd.allFiles && !cmd.changedLines && len(cmd.modules) == 0 &&
		(cmd.scope == "" || cmd.scope == "full")
}

func (cmd *Command) baselinePath(root string) string {
	if cmd.baseline.file == "" {
		return filepath.Join(root, baseline.DefaultName)
	}
	return filepath.Join(root, cmd.baseline.file)
}

func (cmd *Command) loadBaseline(root string) (baseline.File, bool, error) {
	body, err := os.ReadFile(cmd.baselinePath(root))
	if errors.Is(err, os.ErrNotExist) {
		return baseline.File{}, false, nil
	}
	if err != nil {
		return baseline.File{}, false, fmt.Errorf("read baseline: %w", err)
	}
	file, err := baseline.Decode(body)
	if err != nil {
		return baseline.File{}, false, err
	}
	return file, true, nil
}

func (cmd *Command) settle(
	out io.Writer, root string, report findings.Report,
) (findings.Report, error) {
	settled, err := cmd.useBaseline(out, root, report)
	settled.Findings = overlap.Drop(settled.Findings)
	return settled, err
}

func (cmd *Command) useBaseline(
	out io.Writer, root string, report findings.Report,
) (findings.Report, error) {
	if cmd.baseline.mode == baselineIgnore {
		return report, nil
	}
	file, found, err := cmd.loadBaseline(root)
	if err != nil || !found {
		return report, err
	}
	verdict := baseline.Judge(
		file.Entries,
		report.Findings,
		baseline.NewDirSource(cmp.Or(cmd.baseline.tree, root), report.Staged),
	)
	report.Findings = verdict.New
	report.FailOnAny = true
	_, _ = fmt.Fprintf(
		out, "governance: %d known findings suppressed by the baseline\n", len(verdict.Kept),
	)
	if len(verdict.New) > 0 {
		_, _ = fmt.Fprintf(
			out, "governance: %d new findings (the baseline fails on any new finding)\n",
			len(verdict.New),
		)
	}
	if cmd.complete() && len(verdict.Stale) > 0 {
		_, _ = fmt.Fprintf(
			out, "governance: %d stale baseline entries; --baseline write --apply drops them\n",
			len(verdict.Stale),
		)
	}
	return report, nil
}

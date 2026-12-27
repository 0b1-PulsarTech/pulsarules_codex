package governance

import (
	"errors"
	"flag"
	"fmt"
	"io"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/version"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/governance/findings"
)

const (
	formatText  = "text"
	formatSARIF = "sarif"
)

func (cmd *Command) bindFormat(fs *flag.FlagSet) {
	fs.StringVar(
		&cmd.format,
		"format",
		formatText,
		"report format (`"+formatText+"|"+formatSARIF+"`); sarif writes SARIF 2.1.0 to stdout "+
			"and keeps the exit code",
	)
	fs.BoolVar(
		&cmd.reminders,
		"reminders",
		false,
		"also list the findings of analyzers at severity reminder; they never fail the run "+
			"(the strict preset lists them outside --scope commit, --scope history and --pre-push)",
	)
}

func (cmd *Command) checkFormat() error {
	switch cmd.format {
	case formatText, formatSARIF, "":
		return nil
	}
	return fmt.Errorf("%w: invalid --format %q", command.ErrUsage, cmd.format)
}

func (cmd *Command) finishSARIF(stdout, stderr io.Writer, report findings.Report) error {
	doc, err := report.SARIF(version.Current())
	if err != nil {
		return err
	}
	if _, err = stdout.Write(doc); err != nil {
		return fmt.Errorf("write sarif: %w", err)
	}
	_, _ = fmt.Fprintf(stderr, "governance: %s\n", report.Summary())
	writeNotRun(stderr, report)
	return errors.Join(verdict(report), cmd.requireToolsErr(stderr, report))
}

package hookevents

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"maps"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/cli/command"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
)

type Command struct {
	session string
	summary bool
}

func (cmd *Command) Bind(fs *flag.FlagSet) {
	fs.StringVar(&cmd.session, "session", "", "only the events of session `ID`")
	fs.BoolVar(&cmd.summary, "summary", false, "print counts instead of the events")
}

func (cmd *Command) Run(out io.Writer, stateDir string) error {
	if strings.ContainsAny(cmd.session, `/\.`) {
		return fmt.Errorf("%w: --session must be a session id", command.ErrUsage)
	}
	logs := eventlog.Log{Dir: stateDir}.Logs(cmd.session)
	if len(logs) == 0 {
		_, err := fmt.Fprintln(out, "no events")
		return err //nolint:wrapcheck // the writer reports its own cause.
	}
	if cmd.summary {
		return writeSummary(out, eventlog.Summarize(logs))
	}
	return writeEvents(out, logs)
}

func writeEvents(out io.Writer, logs [][]eventlog.Event) error {
	for _, events := range logs {
		for _, event := range events {
			line, err := json.Marshal(event)
			if err != nil {
				return fmt.Errorf("encode hook event: %w", err)
			}
			if _, err = fmt.Fprintf(out, "%s\n", line); err != nil {
				return fmt.Errorf("write hook events: %w", err)
			}
		}
	}
	return nil
}

func writeSummary(out io.Writer, sum eventlog.Summary) error {
	var text strings.Builder
	for _, lang := range slices.Sorted(maps.Keys(sum.Edits)) {
		edited := sum.Edits[lang]
		fmt.Fprintf(&text, "edits %s: %d (%d lines)\n", lang, edited.Count, edited.Lines)
	}
	for _, rule := range slices.Sorted(maps.Keys(sum.Findings)) {
		fmt.Fprintf(&text, "finding %s: %d\n", rule, sum.Findings[rule])
	}
	fmt.Fprintf(&text, "denies: %d\nskill loads: %d\n", sum.Denies, sum.Loads)
	percent := 0
	if sum.DeniedSkills > 0 {
		percent = sum.Converted * 100 / sum.DeniedSkills
	}
	fmt.Fprintf(&text, "deny-to-load: %d of %d denied skills (%d%%)\n",
		sum.Converted, sum.DeniedSkills, percent)
	if sum.LoopNotes+sum.LoopSilent+sum.TurnNotes > 0 {
		fmt.Fprintf(&text, "loops: %d noted, %d silent, %d slow turn\n",
			sum.LoopNotes, sum.LoopSilent, sum.TurnNotes)
	}
	if _, err := io.WriteString(out, text.String()); err != nil {
		return fmt.Errorf("write hook events summary: %w", err)
	}
	return nil
}

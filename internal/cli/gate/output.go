package gate

import (
	"fmt"
	"io"
	"strings"

	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/integrate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
)

func writeReport(out io.Writer, rep report.Report, format string) error {
	if format == "json" {
		doc, err := rep.JSON()
		if err != nil {
			return fmt.Errorf("encode report: %w", err)
		}
		return write(out, string(doc)+"\n")
	}
	return write(out, rep.Text())
}

func write(out io.Writer, text string) error {
	if _, err := io.WriteString(out, text); err != nil {
		return fmt.Errorf("print: %w", err)
	}
	return nil
}

func planText(plan gateplan.Plan, steps []integrate.Action) string {
	var text strings.Builder
	for _, step := range plan {
		fmt.Fprintf(&text, "gate %-12s %s", step.ID, step.Status)
		if step.Reason != "" {
			fmt.Fprintf(&text, " (%s)", step.Reason)
		}
		text.WriteString("\n")
	}
	for _, step := range steps {
		fmt.Fprintf(&text, "merge: %s\n", step.Text)
	}
	text.WriteString("dry run: pass --apply to run the gate and merge\n")
	return text.String()
}

package gate

import (
	"fmt"
	"io"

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

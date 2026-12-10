package compliance

import (
	"fmt"
	"io"
)

func WriteText(out io.Writer, report Report) error {
	sections := []struct {
		title   string
		isGuide bool
	}{
		{
			"compliance: the next 3 tool calls of the same agent after a steer or whole-read event",
			false,
		},
		{
			"start guides: the first 3 tool calls of the agent after each SessionStart or SubagentStart guide",
			true,
		},
	}
	for _, section := range sections {
		if _, err := fmt.Fprintln(out, section.title); err != nil {
			return fmt.Errorf("write compliance: %w", err)
		}
		for _, row := range report.Rows {
			if row.IsGuide != section.isGuide {
				continue
			}
			if err := writeRow(out, row); err != nil {
				return err
			}
		}
	}
	if _, err := fmt.Fprintf(
		out,
		"whole-read events with no matching call: %d\n",
		report.Unmatched,
	); err != nil {
		return fmt.Errorf("write compliance: %w", err)
	}
	return nil
}

func writeRow(out io.Writer, row Row) error {
	judged := row.Events - row.Unresolved
	share := 0.0
	if judged > 0 {
		share = float64(row.Complied) * 100 / float64(judged)
	}
	if _, err := fmt.Fprintf(
		out,
		"%-24s %-28s events=%-4d complied=%-4d ignored=%-4d other=%-4d unresolved=%-4d complied-share=%.1f%%\n",
		row.Project,
		row.Agent,
		row.Events,
		row.Complied,
		row.Ignored,
		row.Other,
		row.Unresolved,
		share,
	); err != nil {
		return fmt.Errorf("write compliance: %w", err)
	}
	return nil
}

package list

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func writeRules(writer io.Writer, req request) error {
	if req.unenforced {
		return writeUnenforced(writer, req)
	}
	if req.format == formatJSON {
		return errors.New("list rules: --format json needs --unenforced")
	}
	_, _ = fmt.Fprintln(writer, "ID\tNAME\tDEPS")
	for _, rule := range req.idx.Rules {
		writeRow(writer, rule.ID, rule.Name, joinOrDash(rule.Dependencies))
	}
	return nil
}

func writePatterns(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "ID\tNAME\tCOMPOSES")
	for _, pattern := range req.idx.Patterns {
		writeRow(writer, pattern.ID, pattern.Name, joinOrDash(pattern.Composes))
	}
	return nil
}

func writeWorkflows(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "ID\tNAME\tCOMPOSES")
	for _, workflow := range req.idx.Workflows {
		composes := slices.Concat(workflow.ComposesRules, workflow.ComposesPatterns)
		writeRow(writer, workflow.ID, workflow.Name, joinOrDash(composes))
	}
	return nil
}

func writeSkills(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "SKILL\tLOAD\tORDER\tDESCRIPTION")
	for _, skill := range req.idx.SkillsOrdered() {
		load := "signal"
		if skill.AlwaysLoad {
			load = "always"
		}
		writeRow(
			writer,
			skill.ID,
			load,
			strconv.Itoa(skill.Order),
			knowledge.FirstSentence(skill.Description),
		)
	}
	return nil
}

func writeSubagents(writer io.Writer, req request) error {
	_, _ = fmt.Fprintln(writer, "ID\tTIER\tACCESS\tSKILLS")
	for _, agent := range req.idx.SubagentsOrdered() {
		writeRow(
			writer,
			agent.ID,
			dashIfEmpty(string(agent.Tier)),
			dashIfEmpty(string(agent.Access)),
			joinOrDash(agent.Skills()),
		)
	}
	return nil
}

func dashIfEmpty(text string) string {
	if text == "" {
		return "-"
	}
	return text
}

func writeRow(writer io.Writer, cells ...string) {
	escaped := make([]string, len(cells))
	for pos, cell := range cells {
		escaped[pos] = printable.Line(cell)
	}
	_, _ = fmt.Fprintln(writer, strings.Join(escaped, "\t"))
}

func joinOrDash(items []string) string {
	if len(items) == 0 {
		return "-"
	}
	return strings.Join(items, ", ")
}

package list

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Command struct{}

func (Command) Bind(*flag.FlagSet) {}

func (Command) Run(index *knowledge.Index, args []string) error {
	return writeList(os.Stdout, index, kindOf(args))
}

func kindOf(args []string) string {
	if len(args) > 0 {
		return args[0]
	}
	return "skills"
}

func writeList(out io.Writer, idx *knowledge.Index, kind string) error {
	writer := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
	switch kind {
	case "skills":
		writeSkills(writer, idx)
	case "rules":
		_, _ = fmt.Fprintln(writer, "ID\tNAME\tDEPS")
		for _, rule := range idx.Rules {
			writeRow(writer, rule.ID, rule.Name, joinOrDash(rule.Dependencies))
		}
	case "patterns":
		_, _ = fmt.Fprintln(writer, "ID\tNAME\tCOMPOSES")
		for _, pattern := range idx.Patterns {
			writeRow(writer, pattern.ID, pattern.Name, joinOrDash(pattern.Composes))
		}
	case "workflows":
		_, _ = fmt.Fprintln(writer, "ID\tNAME\tCOMPOSES")
		for _, workflow := range idx.Workflows {
			composes := slices.Concat(workflow.ComposesRules, workflow.ComposesPatterns)
			writeRow(writer, workflow.ID, workflow.Name, joinOrDash(composes))
		}
	case "subagents":
		writeSubagents(writer, idx)
	default:
		return fmt.Errorf("unknown list kind %q (skills|rules|patterns|workflows|subagents)", kind)
	}
	if flushErr := writer.Flush(); flushErr != nil {
		return fmt.Errorf("flush table: %w", flushErr)
	}
	return nil
}

func writeSkills(writer io.Writer, idx *knowledge.Index) {
	_, _ = fmt.Fprintln(writer, "SKILL\tLOAD\tORDER\tDESCRIPTION")
	for _, skill := range idx.SkillsOrdered() {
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
}

func writeSubagents(writer io.Writer, idx *knowledge.Index) {
	_, _ = fmt.Fprintln(writer, "ID\tTIER\tACCESS\tSKILLS")
	for _, agent := range idx.SubagentsOrdered() {
		writeRow(
			writer,
			agent.ID,
			dashIfEmpty(string(agent.Tier)),
			dashIfEmpty(string(agent.Access)),
			joinOrDash(agent.Skills()),
		)
	}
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

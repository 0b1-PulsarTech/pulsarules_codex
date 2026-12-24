package gate

import (
	"cmp"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	gateplan "github.com/0b1-PulsarTech/pulsarules_codex/internal/gate"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/gate/report"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/hookset"
)

func (plan printedPlan) text() (string, error) {
	var out strings.Builder
	fmt.Fprintf(
		&out, "%s plan: branch %s, target %s, range %s, parallel %d, memory_max %s",
		plan.Command, plan.Branch, plan.Target, plan.Range, plan.Parallel,
		cmp.Or(plan.MemoryMax, "none"),
	)
	if plan.Scope != "" {
		fmt.Fprintf(&out, ", scope %s (%s)", plan.Scope, plan.ScopeOrigin)
	}
	if plan.Stage != "" {
		fmt.Fprintf(&out, ", stage %s (%s)", plan.Stage, plan.StageOrigin)
	}
	out.WriteString("\n")
	if plan.StageArgs != "" {
		out.WriteString(report.StageArgsLabel + plan.StageArgs + "\n")
	}
	if plan.StageLacks != "" {
		out.WriteString(report.StageLacksLabel + plan.StageLacks + "\n")
	}
	if plan.Deferred != "" {
		out.WriteString(report.DeferredLabel + plan.Deferred + "\n")
	}
	var rows strings.Builder
	rows.WriteString("id\tkind\tstatus\torigin\tcommand\n")
	for _, step := range plan.Steps {
		fmt.Fprintf(
			&rows, "%s\t%s\t%s\t%s\t%s\n",
			step.ID, step.Kind, step.Status, originText(step.Origin), step.commandText(),
		)
	}
	table := tabwriter.NewWriter(&out, 0, 0, 2, ' ', 0)
	if _, err := io.WriteString(table, rows.String()); err != nil {
		return "", fmt.Errorf("write the plan: %w", err)
	}
	if err := table.Flush(); err != nil {
		return "", fmt.Errorf("format the plan: %w", err)
	}
	return out.String(), nil
}

func originText(origins []gateplan.Origin) string {
	parts := make([]string, 0, len(origins))
	for _, origin := range origins {
		part := string(origin.Layer)
		if origin.Key != "" {
			part += " (" + string(origin.Key) + ")"
		}
		parts = append(parts, part)
	}
	return cmp.Or(strings.Join(parts, " + "), "-")
}

func (step printedStep) commandText() string {
	words := make([]string, 0, len(step.Env)+len(step.Command))
	for _, pair := range step.Env {
		name, value, _ := strings.Cut(pair, "=")
		words = append(words, name+"="+shellWord(value))
	}
	for _, arg := range step.Command {
		words = append(words, shellWord(arg))
	}
	text := cmp.Or(strings.Join(words, " "), step.Action, "-")
	if step.Dir != "" {
		text = "cd " + shellWord(step.Dir) + " && " + text
	}
	if step.Reason != "" {
		text += "  # " + step.Reason
	}
	return text
}

func shellWord(word string) string {
	if word != "" && !strings.ContainsAny(word, " \t\n'\"\\$`;&|<>()*?[]{}#!~") {
		return word
	}
	return hookset.ShellQuote(word)
}

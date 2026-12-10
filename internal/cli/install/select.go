package install

import (
	"fmt"
	"io"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcp"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/host/mcpserver"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/selection"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func resolveSelection(
	cmd *Command,
	idx *knowledge.Index,
	console *prompter,
) (selection.Choice, error) {
	switch {
	case cmd.keepSkills:
		return selection.Choice{}, nil
	case cmd.routerOnly:
		return selection.Choice{RouterOnly: true}, nil
	case cmd.all:
		return selection.Choice{All: true}, nil
	case cmd.skills != nil:
		return selection.Choice{IDs: cmd.skills}, nil
	case console.isTerminal:
		return promptSkillSelection(idx, console)
	// A non-TTY fails: prompting would hang CI, and installing everything would
	// ignore the caller's choice.
	default:
		return selection.Choice{}, fmt.Errorf(
			"no --all/--skills/--router-only given and stdin is not a terminal: " +
				"pass --all to install every skill of the project languages, or --skills a,b,c to choose",
		)
	}
}

func printSkillCatalog(out io.Writer, catalog []knowledge.Skill) {
	_, _ = fmt.Fprintln(out, "Select skills to install (mandatory skills are always included):")
	for pos, skill := range catalog {
		mark, note := " ", ""
		if skill.AlwaysLoad {
			// Mandatory skills show pre-selected and locked, so the user sees the whole
			// baseline.
			mark, note = "x", " (mandatory, locked)"
		}
		_, _ = fmt.Fprintf(
			out,
			"  %2d. [%s] %s - %s%s\n",
			pos+1,
			mark,
			printable.Line(skill.ID),
			printable.Line(knowledge.FirstSentence(skill.Description)),
			note,
		)
	}
}

func promptSkillSelection(idx *knowledge.Index, console *prompter) (selection.Choice, error) {
	catalog := idx.SkillsOrdered()
	printSkillCatalog(console.out, catalog)
	line := console.ask("skills> (e.g. 1,4,7-9 | a = all | Enter = mandatory-only): ")

	picked, err := parseSkillSelection(line, len(catalog))
	if err != nil {
		return selection.Choice{}, fmt.Errorf("parse skill selection: %w", err)
	}
	ids := make([]string, 0, len(picked))
	for _, choice := range picked {
		ids = append(ids, catalog[choice-1].ID)
	}
	// Choice.Resolve unions the mandatory skills in regardless of what is picked.
	return selection.Choice{IDs: ids}, nil
}

func parseSkillSelection(input string, total int) ([]int, error) {
	input = strings.TrimSpace(input)
	if input == "" {
		// Blank input selects nothing; the caller reads that as the mandatory-only baseline.
		return nil, nil
	}
	if strings.EqualFold(input, "a") {
		return allChoices(total), nil
	}

	var indices []int
	for token := range strings.SplitSeq(input, ",") {
		token = strings.TrimSpace(token)
		if token == "" {
			continue
		}
		start, end, parseErr := parseToken(token, total)
		if parseErr != nil {
			return nil, parseErr
		}
		for choice := start; choice <= end; choice++ {
			indices = append(indices, choice)
		}
	}
	slices.Sort(indices)
	return slices.Compact(indices), nil
}

func allChoices(total int) []int {
	all := make([]int, total)
	for slot := range all {
		all[slot] = slot + 1
	}
	return all
}

func parseToken(token string, total int) (start, end int, err error) {
	start, end, err = parseSelectionRange(token)
	if err != nil {
		return 0, 0, err
	}
	if start < 1 || end > total || start > end {
		return 0, 0, fmt.Errorf("selection %q out of range 1-%d", token, total)
	}
	return start, end, nil
}

func parseSelectionRange(token string) (start, end int, err error) {
	before, after, isRange := strings.Cut(token, "-")
	if !isRange {
		num, convErr := strconv.Atoi(token)
		if convErr != nil {
			return 0, 0, fmt.Errorf("parse selection %q: %w", token, convErr)
		}
		return num, num, nil
	}
	start, err = strconv.Atoi(strings.TrimSpace(before))
	if err != nil {
		return 0, 0, fmt.Errorf("parse range start %q: %w", token, err)
	}
	end, err = strconv.Atoi(strings.TrimSpace(after))
	if err != nil {
		return 0, 0, fmt.Errorf("parse range end %q: %w", token, err)
	}
	return start, end, nil
}

func (cmd *Command) routerSkills(
	idx *knowledge.Index, choice selection.Choice, ids []string, settings mcpserver.Settings,
	installed []string,
) []string {
	base := ids
	if choice.RouterOnly {
		base = nil
		for _, skill := range idx.Skills {
			base = append(base, skill.ID)
		}
	}
	if cmd.noMCP {
		return slices.Concat(base, cmd.generatedOnDisk(idx, installed))
	}
	// Generated skills are outside the selection; the router names the ones this install writes.
	planned, _ := mcp.Planned(
		idx,
		choice.Languages,
		mcp.WiredLanguages(choice.Languages, settings),
	)
	for _, skill := range planned {
		base = append(base, skill.ID)
	}
	return base
}

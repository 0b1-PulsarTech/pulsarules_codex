package findings

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Compact(perGroup int) Layout {
	form := CLI()
	form.perGroup = max(perGroup, 1)
	return form
}

func HookCompact(perGroup int) Layout {
	form := Hook()
	form.perGroup = max(perGroup, 1)
	return form
}

type group struct {
	id    string
	hits  []finding.Finding
	worst finding.Severity
}

func groupByAnalyzer(hits []finding.Finding) []group {
	var groups []group
	index := map[string]int{}
	for _, hit := range hits {
		pos, seen := index[hit.AnalyzerID]
		if !seen {
			pos = len(groups)
			index[hit.AnalyzerID] = pos
			groups = append(groups, group{id: hit.AnalyzerID, worst: hit.Severity})
		}
		groups[pos].hits = append(groups[pos].hits, hit)
		groups[pos].worst = max(groups[pos].worst, hit.Severity)
	}
	slices.SortStableFunc(
		groups,
		func(left, right group) int { return int(right.worst - left.worst) },
	)
	for pos := range groups {
		slices.SortStableFunc(groups[pos].hits, func(left, right finding.Finding) int {
			return int(right.Severity - left.Severity)
		})
	}
	return groups
}

func Listed(hits []finding.Finding, perGroup int) []finding.Finding {
	var listed []finding.Finding
	for _, grp := range groupByAnalyzer(hits) {
		listed = append(listed, grp.hits[:min(len(grp.hits), perGroup)]...)
	}
	return listed
}

func writeGroups(out *strings.Builder, hits []finding.Finding, form Layout) {
	for _, grp := range groupByAnalyzer(hits) {
		label := grp.worst.String()
		if form.upper {
			label = strings.ToUpper(label)
		}
		_, _ = fmt.Fprintf(out, "%s[%s] %s: %d finding(s)\n",
			form.indent, label, printable.Line(grp.id), len(grp.hits))
		first := grp.hits[0]
		if summary := strings.TrimSpace(first.RuleSummary); form.withRule && summary != "" {
			rule := printable.Line(knowledge.FirstSentence(summary))
			out.WriteString(form.arrow + "rule: " + rule + "\n")
		}
		writeSkillLine(out, groupSkills(grp.hits), form)
		if sharesSuggestion(grp.hits) && first.Suggestion != "" {
			out.WriteString(form.arrow + "hint: " + printable.Line(first.Suggestion) + "\n")
		}
		writeLocations(out, grp.hits, form)
	}
}

func sharesSuggestion(hits []finding.Finding) bool {
	return !slices.ContainsFunc(hits, func(hit finding.Finding) bool {
		return hit.Suggestion != hits[0].Suggestion
	})
}

func writeLocations(out *strings.Builder, hits []finding.Finding, form Layout) {
	hasOwnHints := !sharesSuggestion(hits)
	for _, hit := range hits[:min(len(hits), form.perGroup)] {
		out.WriteString(form.arrow)
		if loc := location(hit); loc != "" {
			out.WriteString(loc + " ")
		}
		out.WriteString(printable.Line(hit.Message) + "\n")
		if hasOwnHints && hit.Suggestion != "" {
			out.WriteString(form.arrow + "  hint: " + printable.Line(hit.Suggestion) + "\n")
		}
	}
	if rest := len(hits) - form.perGroup; rest > 0 {
		_, _ = fmt.Fprintf(out, "%s... and %d more\n", form.arrow, rest)
	}
}

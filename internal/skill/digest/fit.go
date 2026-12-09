package digest

import (
	"cmp"
	"fmt"
	"slices"
	"strings"
)

const separator = "\n\n"

type Fitted struct {
	Text string
	// Rest holds, per section language, the digest lines the budget cut away.
	Rest map[string]string
}

func Fit(sections []Section, budget int) Fitted {
	room := budget - len(separator)*max(len(sections)-1, 0)
	fitted := Fitted{Rest: map[string]string{}}
	parts := make([]string, 0, len(sections))
	for idx, share := range shares(sections, room) {
		kept, rest := cut(sections[idx], share)
		parts = append(parts, kept)
		if rest != "" {
			fitted.Rest[sections[idx].Language] = rest
		}
	}
	fitted.Text = strings.Join(parts, separator)
	return fitted
}

func shares(sections []Section, room int) []int {
	// Smallest first: a section under its even share hands what it leaves to the larger ones.
	order := make([]int, len(sections))
	for idx := range order {
		order[idx] = idx
	}
	slices.SortStableFunc(order, func(left, right int) int {
		return cmp.Compare(len(sections[left].Text), len(sections[right].Text))
	})
	allotted := make([]int, len(sections))
	for done, idx := range order {
		share := max(room, 0) / (len(order) - done)
		allotted[idx] = min(len(sections[idx].Text), share)
		room -= allotted[idx]
	}
	return allotted
}

func cut(section Section, room int) (kept, rest string) {
	if len(section.Text) <= room {
		return section.Text, ""
	}
	skills := strings.Join(section.Skills, ", ")
	note := fmt.Sprintf("- (cut at the size limit; the rest is in: %s)", skills)
	lines := strings.SplitAfter(section.Text, "\n")
	if len(lines[0])+len(note) > room {
		return fmt.Sprintf("Rules digest for %s left out (size limit); load skills: %s.",
			section.Language, skills), section.Text
	}
	var out strings.Builder
	out.WriteString(lines[0])
	next := 1
	for ; next < len(lines) && out.Len()+len(lines[next])+len(note) <= room; next++ {
		out.WriteString(lines[next])
	}
	out.WriteString(note)
	header := fmt.Sprintf("Rules digest for %s code, the clauses the session start left out; "+
		"the named skill holds the full text and examples.\n", section.Language)
	return out.String(), header + heading(lines[:next], lines[next]) +
		strings.Join(lines[next:], "")
}

func heading(kept []string, next string) string {
	// A cut inside a skill's lines repeats that skill's name above the rest.
	if !strings.HasPrefix(next, "- ") {
		return ""
	}
	for idx := len(kept) - 1; idx > 0; idx-- {
		if !strings.HasPrefix(kept[idx], "- ") {
			return kept[idx]
		}
	}
	return ""
}

package familycheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/family"
)

func Families(idx *knowledge.Index) []string {
	var problems []string
	concepts := map[string][]string{}
	for _, fam := range idx.Families {
		for _, line := range fam.Base.FenceLines() {
			problems = append(problems, fmt.Sprintf(
				"%s:%d: a family base holds no code fence; move it to a language examples file",
				fam.Base.Path, line,
			))
		}
		for _, member := range fam.Members {
			problems = append(problems, memberProblems(idx, member)...)
			for _, item := range member.Resolved {
				concepts[member.ID] = append(concepts[member.ID], item.ID)
			}
		}
	}
	problems = append(problems, anchorProblems(idx, concepts)...)
	// A base line renders into every language, so one defect repeats once per rule.
	seen := map[string]bool{}
	return slices.DeleteFunc(problems, func(problem string) bool {
		repeated := seen[problem]
		seen[problem] = true
		return repeated
	})
}

func memberProblems(idx *knowledge.Index, member family.Member) []string {
	var problems []string
	if _, isPattern := idx.Pattern(member.ID); isPattern && idx.RuleExists(member.ID) {
		problems = append(problems, fmt.Sprintf(
			"%s: id %q names both a rule and a pattern", member.Doc.Path, member.ID,
		))
	}
	for _, item := range member.Resolved {
		switch item.Lang.Kind {
		case family.KindNA:
			if !family.HasCodeSpan(item.Lang.Sentence()) {
				problems = append(problems, fmt.Sprintf(
					"%s:%d: N/A fact for %q names no construct in a code span",
					member.Doc.Path, item.Lang.TextLine(), item.ID,
				))
			}
		case family.KindSee:
			problems = append(problems, seeProblems(idx, member, item)...)
		}
	}
	return problems
}

func seeProblems(idx *knowledge.Index, member family.Member, item family.Resolved) []string {
	where := fmt.Sprintf("%s:%d", member.Doc.Path, item.Lang.TextLine())
	target, ok := firstLink(item.Lang.Sentence())
	if !ok {
		return []string{fmt.Sprintf("%s: See in %q needs a [[rule]] target", where, item.ID)}
	}
	target, _, _ = strings.Cut(target, "#")
	var problems []string
	for _, skill := range idx.Skills {
		own := skill.ComposeRules
		if member.IsPattern() {
			own = skill.ComposePatterns
		}
		if slices.Contains(own, member.ID) &&
			!slices.Contains(skill.ComposeRules, target) &&
			!slices.Contains(skill.ComposePatterns, target) {
			problems = append(problems, fmt.Sprintf(
				"%s: skill %q composes %q but not %q named by its See",
				where, skill.ID, member.ID, target,
			))
		}
	}
	return problems
}

func firstLink(text string) (string, bool) {
	_, rest, found := strings.Cut(text, "[[")
	link, _, closed := strings.Cut(rest, "]]")
	return link, found && closed && link != ""
}

func anchorProblems(idx *knowledge.Index, concepts map[string][]string) []string {
	var problems []string
	for _, rule := range idx.Rules {
		inFence := false
		for pos, line := range strings.Split(idx.Body(knowledge.KindRule, rule.ID), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "```") {
				inFence = !inFence
			}
			if inFence {
				continue
			}
			for _, link := range links(line) {
				if problem := anchorProblem(idx, concepts, link); problem != "" {
					where := idx.Position(knowledge.KindRule, rule.ID, pos+1)
					problems = append(problems, fmt.Sprintf("%s: %s", where, problem))
				}
			}
		}
	}
	return problems
}

func withoutCodeSpans(line string) string {
	var kept strings.Builder
	for {
		before, rest, found := strings.Cut(line, "`")
		kept.WriteString(before)
		_, after, closed := strings.Cut(rest, "`")
		if !found || !closed {
			kept.WriteString(rest)
			return kept.String()
		}
		line = after
	}
}

func links(line string) []string {
	var found []string
	line = withoutCodeSpans(line)
	for {
		_, rest, ok := strings.Cut(line, "[[")
		link, after, closed := strings.Cut(rest, "]]")
		if !ok || !closed {
			return found
		}
		if strings.Contains(link, "#") {
			found = append(found, link)
		}
		line = after
	}
}

func anchorProblem(idx *knowledge.Index, concepts map[string][]string, link string) string {
	ruleID, concept, _ := strings.Cut(link, "#")
	if !idx.RuleExists(ruleID) {
		return fmt.Sprintf("anchor [[%s]] names unknown rule %q", link, ruleID)
	}
	if !slices.Contains(concepts[ruleID], concept) {
		return fmt.Sprintf("anchor [[%s]] names no concept of rule %q", link, ruleID)
	}
	return ""
}

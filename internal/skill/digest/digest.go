package digest

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/clause"
)

const MaxBytes = 6000

var (
	ErrUnknownClause = errors.New("digest names an unknown clause")
	ErrNotComposed   = errors.New("digest names a rule the skill does not compose")
	ErrBadCount      = errors.New("digest sentence count is not a positive number")
)

type Section struct {
	Language string
	Skills   []string
	Text     string
}

type Request struct {
	Languages []string
	Installed func(id string) bool
}

func Languages(idx *knowledge.Index) []string {
	var langs []string
	for _, skill := range idx.Skills {
		if len(skill.Digest) > 0 && len(skill.Languages) > 0 {
			langs = append(langs, skill.Languages[0])
		}
	}
	slices.Sort(langs)
	return slices.Compact(langs)
}

func Render(idx *knowledge.Index, req Request) ([]Section, error) {
	var sections []Section
	done := map[string]bool{}
	for _, lang := range req.Languages {
		section := Section{Language: lang}
		var body strings.Builder
		for _, skill := range idx.SkillsOrdered() {
			if len(skill.Digest) == 0 || done[skill.ID] || !idx.Fits(skill.ID, lang) ||
				(req.Installed != nil && !req.Installed(skill.ID)) {
				continue
			}
			lines, err := skillLines(idx, skill)
			if err != nil {
				return nil, err
			}
			done[skill.ID] = true
			section.Skills = append(section.Skills, skill.ID)
			body.WriteString(skill.ID + ":\n" + lines)
		}
		if len(section.Skills) == 0 {
			continue
		}
		section.Text = fmt.Sprintf("Rules digest for %s code in this repo, one line per rule "+
			"clause [rule#clause]; the named skill holds the full text and examples.\n%s",
			lang, body.String())
		sections = append(sections, section)
	}
	return sections, nil
}

func skillLines(idx *knowledge.Index, skill knowledge.Skill) (string, error) {
	var out strings.Builder
	for _, entry := range skill.Digest {
		ref, count, _ := strings.Cut(entry, ":")
		ruleID, anchor, _ := strings.Cut(ref, "#")
		if !slices.Contains(skill.ComposeRules, ruleID) {
			return "", fmt.Errorf("%w: skill %q, %q", ErrNotComposed, skill.ID, entry)
		}
		clauses := clause.Of(idx, ruleID)
		found := slices.IndexFunc(clauses, func(item clause.Clause) bool {
			return item.Anchor == anchor
		})
		if found < 0 {
			return "", fmt.Errorf("%w: skill %q, %q", ErrUnknownClause, skill.ID, entry)
		}
		wanted, err := sentenceCount(count)
		if err != nil {
			return "", fmt.Errorf("%w: skill %q, %q", err, skill.ID, entry)
		}
		out.WriteString("- " + sentences(clauses[found].Text, wanted) + " [" + ref + "]\n")
	}
	return out.String(), nil
}

func sentenceCount(raw string) (int, error) {
	if raw == "" {
		return 1, nil
	}
	count, err := strconv.Atoi(raw)
	if err != nil || count < 1 {
		return 0, ErrBadCount
	}
	return count, nil
}

func sentences(text string, count int) string {
	var taken []string
	for rest := text; rest != "" && len(taken) < count; {
		first := knowledge.FirstSentence(rest)
		taken = append(taken, first)
		rest = strings.TrimSpace(strings.TrimPrefix(rest, first))
	}
	return strings.Join(taken, " ")
}

package plaincheck

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type member struct {
	isPattern bool
	id        string
}

func Plain(idx *knowledge.Index) []string {
	migrated := map[member]bool{}
	for _, fam := range idx.Families {
		for _, famMember := range fam.Members {
			migrated[member{isPattern: famMember.IsPattern(), id: famMember.ID}] = true
		}
	}
	var rules, patterns []string
	for _, rule := range idx.Rules {
		if !migrated[member{id: rule.ID}] {
			rules = append(rules, rule.ID)
		}
	}
	for _, pattern := range idx.Patterns {
		if !migrated[member{isPattern: true, id: pattern.ID}] {
			patterns = append(patterns, pattern.ID)
		}
	}
	return slices.DeleteFunc(
		[]string{plainLine("rules", rules), plainLine("patterns", patterns)},
		func(line string) bool { return line == "" },
	)
}

func plainLine(kind string, ids []string) string {
	if len(ids) == 0 {
		return ""
	}
	slices.Sort(ids)
	return fmt.Sprintf(
		"%d %s still in the plain format, not a family: %s",
		len(ids),
		kind,
		strings.Join(ids, ", "),
	)
}

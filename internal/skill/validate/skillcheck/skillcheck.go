package skillcheck

import (
	"fmt"
	"io/fs"
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language/detect"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func Roles(idx *knowledge.Index) []string {
	var problems []string
	check := func(kind string, skills []knowledge.Skill) {
		for _, skill := range skills {
			if skill.Role != "" && !knowledge.ValidRole(skill.Role) {
				problems = append(problems, fmt.Sprintf(
					"%s %q has role %q, want navigation or style", kind, skill.ID, skill.Role,
				))
			}
		}
	}
	check("skill", idx.Skills)
	check("generated skill", idx.Generated)
	return problems
}

func Generated(templates fs.FS) func(*knowledge.Index) []string {
	return func(idx *knowledge.Index) []string {
		var problems []string
		seen := make([]string, 0, len(idx.Generated))
		for _, skill := range idx.Generated {
			if slices.ContainsFunc(
				idx.Skills,
				func(own knowledge.Skill) bool { return own.ID == skill.ID },
			) {
				problems = append(problems, fmt.Sprintf(
					"generated skill %q duplicates a standard skill", skill.ID,
				))
			}
			if slices.Contains(seen, skill.ID) {
				problems = append(problems, fmt.Sprintf(
					"generated skill %q is listed twice", skill.ID,
				))
			}
			seen = append(seen, skill.ID)
			problems = append(problems, templateProblems(templates, skill)...)
		}
		return problems
	}
}

func templateProblems(templates fs.FS, skill knowledge.Skill) []string {
	var problems []string
	header := "skills/" + skill.ID + ".header.md"
	if _, err := fs.Stat(templates, header); err != nil {
		problems = append(problems, fmt.Sprintf(
			"generated skill %q has no template %s", skill.ID, header,
		))
	}
	for _, name := range skill.Languages {
		if _, err := detect.ParseLanguage(name); err != nil {
			problems = append(problems, fmt.Sprintf(
				"generated skill %q has unknown language %q", skill.ID, name,
			))
		}
	}
	return problems
}

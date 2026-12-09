package findings

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/analyzer/finding"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/printable"
)

func writeSkillLine(out *strings.Builder, skills string, form Layout) {
	if skills == "" {
		return
	}
	out.WriteString(form.arrow + "skill: " + printable.Line(skills) + "\n")
}

func groupSkills(hits []finding.Finding) string {
	var skills []string
	for _, hit := range hits {
		for name := range strings.SplitSeq(hit.Skills, ", ") {
			if name != "" && !slices.Contains(skills, name) {
				skills = append(skills, name)
			}
		}
	}
	return strings.Join(skills, ", ")
}

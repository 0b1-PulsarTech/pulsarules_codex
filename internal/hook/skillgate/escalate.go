package skillgate

import (
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/review"
)

func ChangedLines(call Call) int {
	total := lineCount(call.Content)
	for _, edit := range call.Edits {
		total += max(lineCount(edit.Old), lineCount(edit.New))
	}
	return total
}

func lineCount(text string) int {
	if text == "" {
		return 0
	}
	return strings.Count(strings.TrimSuffix(text, "\n"), "\n") + 1
}

func (gate Gate) Observe(call Call, found review.Findings) error {
	lang := languageOf(call.FilePath)
	if gate.Index == nil || call.PerCall || lang == "" {
		return nil
	}
	state := gate.Store.Load(call.Session, call.AgentID)
	if state.Lines == nil {
		state.Lines = map[string]int{}
	}
	state.Lines[lang] += ChangedLines(call)
	// found is the post-edit analysis that already ran, so this adds no governance run.
	if state.Lines[lang] >= gate.Config.LinesOrDefault() && found.Total > 0 {
		if skill := gate.findingSkill(found.Text, lang); skill != "" {
			if state.Pending == nil {
				state.Pending = map[string]Escalation{}
			}
			state.Pending[lang] = Escalation{Skill: skill, Quote: firstFinding(found.Text)}
			state.Lines[lang] = 0
		}
	}
	return gate.Store.Save(call.Session, call.AgentID, state)
}

func (gate Gate) findingSkill(text, lang string) string {
	const marker = "skill: "
	for _, after := range strings.Split(text, marker)[1:] {
		end := strings.IndexFunc(after, func(char rune) bool {
			return (char < 'a' || char > 'z') && (char < '0' || char > '9') && char != '-'
		})
		if end < 0 {
			end = len(after)
		}
		id := after[:end]
		if _, known := gate.Index.Skill(id); known && gate.Installed(id) {
			return id
		}
	}
	for _, skill := range gate.Index.SkillsOrdered() {
		if skill.Role == "style" && slices.Contains(skill.Languages, lang) &&
			gate.Installed(skill.ID) {
			return skill.ID
		}
	}
	return ""
}

func firstFinding(text string) string {
	const limit = 240
	rule := ""
	for line := range strings.Lines(text) {
		line = strings.TrimSpace(line)
		switch {
		case line == "" || strings.HasSuffix(line, ":"),
			strings.HasPrefix(line, "hint: "), strings.HasPrefix(line, "rule: "),
			strings.HasPrefix(line, "skill: "):
		case strings.HasPrefix(line, "["):
			// A "[warning] file-size: 1 finding(s)" header names the rule of the lines below it.
			_, after, _ := strings.Cut(line, "] ")
			rule, _, _ = strings.Cut(after, ":")
		default:
			if rule != "" {
				line = rule + ": " + line
			}
			return line[:min(len(line), limit)]
		}
	}
	return ""
}

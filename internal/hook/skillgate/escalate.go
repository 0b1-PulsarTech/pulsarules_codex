package skillgate

import (
	"errors"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/hook/eventlog"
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
	skill := gate.findingSkill(found.Text, lang)
	file := relativeFile(call)
	history := gate.events().Read(call.Session, call.AgentID)
	events := append(
		[]eventlog.Event{{Kind: eventlog.KindEdit, Language: lang, Lines: ChangedLines(call)}},
		eventlog.NewFindings(history, eventlog.Report{
			File: file, Language: lang, Skill: skill, Text: found.Text,
		})...,
	)
	appendErr := gate.events().Append(call.Session, call.AgentID, events...)
	state := gate.Store.Load(call.Session, call.AgentID)
	state.Touched = withFile(state.Touched, lang, file)
	state = gate.escalate(call, state, lang, found)
	return errors.Join(appendErr, gate.Store.Save(call.Session, call.AgentID, state))
}

func relativeFile(call Call) string {
	if paths := writtenPaths(call); len(paths) == 1 {
		return paths[0]
	}
	return call.FilePath
}

func withFile(touched map[string][]string, lang, file string) map[string][]string {
	const maxTouched = 20
	if touched == nil {
		touched = map[string][]string{}
	}
	if files := touched[lang]; !slices.Contains(files, file) {
		touched[lang] = append(files, file)[max(0, len(files)+1-maxTouched):]
	}
	return touched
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
			strings.HasPrefix(line, "skill: "), strings.HasPrefix(line, "not checked: "):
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

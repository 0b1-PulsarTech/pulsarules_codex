package validate

import (
	"fmt"
	"slices"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/skill/render"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

func nonCanonicalSections(idx *knowledge.Index) []string {
	var problems []string
	check := func(kind knowledge.Kind, id string) {
		names, err := render.UnknownSections(idx.Body(kind, id))
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s %q: %v", kind, id, err))
			return
		}
		for _, name := range names {
			problems = append(problems, fmt.Sprintf(
				"%s %q defines non-canonical section %q", kind, id, name,
			))
		}
	}
	for _, rule := range idx.Rules {
		check(knowledge.KindRule, rule.ID)
	}
	for _, pattern := range idx.Patterns {
		check(knowledge.KindPattern, pattern.ID)
	}
	return problems
}

func codeShapedRuleExamples(idx *knowledge.Index) []string {
	var problems []string
	for _, rule := range idx.Rules {
		langs := codeLangs(rule)
		if len(langs) == 0 {
			continue
		}
		section := exampleSection(idx.Body(knowledge.KindRule, rule.ID))
		if slices.ContainsFunc(exampleFences(section), func(fence codeFence) bool {
			return slices.Contains(langs, fence.lang) && hasCode(fence.text)
		}) {
			continue
		}
		problems = append(problems, fmt.Sprintf(
			"rules %q is tagged for code but its examples section has no fenced %s example",
			rule.ID, strings.Join(langs, " or "),
		))
	}
	return problems
}

func codeLangs(rule knowledge.Rule) []string {
	if strings.HasPrefix(rule.Path, "rules/process/") {
		return nil
	}
	var langs []string
	for _, tag := range rule.Tags {
		langs = append(langs, fenceLangs(language.ID(tag))...)
	}
	return langs
}

func hasCode(text string) bool {
	return slices.ContainsFunc(strings.Split(text, "\n"), func(line string) bool {
		trimmed := strings.TrimSpace(line)
		return trimmed != "" && !strings.HasPrefix(trimmed, "//")
	})
}

func exampleSection(body string) string {
	_, rest, found := strings.Cut(body, `{{define "examples"}}`)
	if !found {
		return ""
	}
	section, _, _ := strings.Cut(rest, "{{end}}")
	return section
}

func fenceLangs(id language.ID) []string {
	// A svelte rule shows script in either TypeScript spelling or a svelte fence.
	switch id {
	case language.Go:
		return []string{"go"}
	case language.Dart:
		return []string{"dart"}
	case language.TypeScript:
		return []string{"ts", "typescript"}
	case language.JavaScript:
		return []string{"js", "javascript"}
	case language.Svelte:
		return []string{"svelte", "ts", "typescript"}
	}
	return nil
}

func goCounterparts(idx *knowledge.Index) []string {
	var problems []string
	for _, rule := range idx.Rules {
		if lang, ok := nonGoLanguage(rule); ok {
			problems = append(problems, counterpartProblems(idx, rule, lang)...)
		}
	}
	return problems
}

func nonGoLanguage(rule knowledge.Rule) (string, bool) {
	if slices.Contains(rule.Tags, string(language.Go)) {
		return "", false
	}
	others := []language.ID{
		language.Dart, language.TypeScript, language.JavaScript, language.Svelte,
		language.Vue, language.Python, language.Rust, language.Java, language.Kotlin,
	}
	for _, tag := range rule.Tags {
		if slices.Contains(others, language.ID(tag)) {
			return tag, true
		}
	}
	return "", false
}

func counterpartProblems(idx *knowledge.Index, rule knowledge.Rule, lang string) []string {
	switch {
	case rule.GoCounterpart == "":
		return []string{fmt.Sprintf(
			"rules %q is tagged %s and has no go_counterpart; name its Go rule or set none",
			rule.ID, lang,
		)}
	case rule.GoCounterpart == "none" && rule.GoCounterpartReason == "":
		return []string{fmt.Sprintf(
			"rules %q: go_counterpart none needs a go_counterpart_reason naming the forcing fact",
			rule.ID,
		)}
	case rule.GoCounterpart != "none" && !idx.RuleExists(rule.GoCounterpart):
		return []string{fmt.Sprintf(
			"rules %q: go_counterpart %q is not a rule", rule.ID, rule.GoCounterpart,
		)}
	}
	return nil
}

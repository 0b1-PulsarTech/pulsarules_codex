package checkedby

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
	"github.com/0b1-PulsarTech/pulsarules_codex/internal/ordered"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge/checker"
)

type AnalyzerLanguages func(id string) (languages []language.ID, known bool)

type Scope struct {
	Languages []string
	Lookup    AnalyzerLanguages
}

func (scope Scope) runsHere(analyzer string) bool {
	languages, known := scope.Lookup(analyzer)
	if !known {
		return false
	}
	if len(languages) == 0 {
		return true
	}
	// A language-neutral skill installs for every language, so only a neutral analyzer covers it.
	return len(scope.Languages) > 0 && !slices.ContainsFunc(scope.Languages, func(own string) bool {
		return !slices.Contains(languages, language.ID(own))
	})
}

func (scope Scope) names(refs []string) []string {
	var labels []string
	for _, ref := range refs {
		analyzer, linter := checker.Split(ref)
		if !scope.runsHere(analyzer) {
			continue
		}
		labels = append(labels, checkerName(analyzer, linter))
	}
	return ordered.Dedupe(labels)
}

func checkerName(analyzer, linter string) string {
	if linter != "" {
		return linter
	}
	return analyzer
}

func Annotate(
	must string, rule knowledge.Rule, anchors []string, scope Scope,
) string {
	if scope.Lookup == nil || len(rule.EnforcedBy) == 0 {
		return must
	}
	var out []string
	pending, indent := "", ""
	flush := func() {
		if pending == "" {
			return
		}
		// Trailing blank lines belong between items, not to the clause above them.
		kept := len(out)
		for kept > 0 && strings.TrimSpace(out[kept-1]) == "" {
			kept--
		}
		tail := slices.Clone(out[kept:])
		out = append(out[:kept], indent+"Checked by: "+pending+".")
		out = append(out, tail...)
		pending = ""
	}
	position := 0
	for line := range strings.SplitSeq(must, "\n") {
		if isClauseStart(line) {
			flush()
			anchor := strconv.Itoa(position + 1)
			if position < len(anchors) {
				anchor = anchors[position]
			}
			position++
			pending = strings.Join(scope.names(rule.EnforcedBy[anchor]), ", ")
			indent = contentIndent(line)
		}
		out = append(out, line)
	}
	flush()
	return strings.Join(out, "\n")
}

func contentIndent(line string) string {
	number, _, _ := strings.Cut(line, ". ")
	return strings.Repeat(" ", len(number)+len(". "))
}

func isClauseStart(line string) bool {
	number, _, found := strings.Cut(line, ". ")
	if !found {
		return false
	}
	_, err := strconv.Atoi(number)
	return err == nil
}

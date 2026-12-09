package clause

import (
	"slices"
	"strconv"
	"strings"

	"github.com/0b1-PulsarTech/pulsarules_codex/knowledge"
)

type Clause struct {
	Anchor string
	Number int
	Title  string
	Text   string
}

type Unenforced struct {
	Rule   string
	Anchor string
	Title  string
}

func Of(idx *knowledge.Index, ruleID string) []Clause {
	anchors := idx.Anchors(ruleID)
	items := texts(idx.Body(knowledge.KindRule, ruleID))
	clauses := make([]Clause, 0, len(items))
	for pos, text := range items {
		anchor := strconv.Itoa(pos + 1)
		if pos < len(anchors) {
			anchor = anchors[pos]
		}
		clauses = append(clauses, Clause{
			Anchor: anchor, Number: pos + 1, Title: knowledge.FirstSentence(text), Text: text,
		})
	}
	return clauses
}

type Report struct {
	Clauses  []Unenforced
	Judgment int
}

func Gaps(idx *knowledge.Index) Report {
	var out Report
	for _, rule := range idx.Rules {
		clauses := Of(idx, rule.ID)
		for _, item := range clauses {
			switch {
			case slices.Contains(rule.Judgment, item.Anchor):
				out.Judgment++
			case !enforces(rule, item.Anchor, len(clauses)):
				out.Clauses = append(out.Clauses, Unenforced{rule.ID, item.Anchor, item.Title})
			}
		}
	}
	return out
}

func enforces(rule knowledge.Rule, anchor string, clauses int) bool {
	if len(rule.EnforcedBy[anchor]) > 0 {
		return true
	}
	return clauses == 1 && len(rule.Analyzers) == 1
}

func titles(body string) []string {
	items := texts(body)
	for pos, item := range items {
		items[pos] = knowledge.FirstSentence(item)
	}
	return items
}

func texts(body string) []string {
	_, rest, found := strings.Cut(body, `{{define "must"}}`)
	if !found {
		return nil
	}
	section, _, _ := strings.Cut(rest, "{{end}}")
	var items []string
	for line := range strings.SplitSeq(section, "\n") {
		number, text, isItem := strings.Cut(line, ". ")
		if _, err := strconv.Atoi(number); err == nil && isItem {
			items = append(items, text)
		} else if len(items) > 0 && strings.HasPrefix(line, "   ") {
			items[len(items)-1] += " " + strings.TrimSpace(line)
		}
	}
	return items
}

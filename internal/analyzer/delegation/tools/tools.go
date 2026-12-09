package tools

import (
	"slices"

	"github.com/0b1-PulsarTech/pulsarules_codex/internal/language"
)

type Tool struct {
	Name      string
	Analyzer  string
	Languages []language.ID
}

type Status struct {
	Name          string
	Path          string
	Found         bool
	NotApplicable bool
	Languages     []language.ID
	Analyzers     []string
}

func (tool Tool) Applies(has func(language.ID) bool) bool {
	if has == nil || len(tool.Languages) == 0 {
		return true
	}
	return slices.ContainsFunc(tool.Languages, has)
}

func Probe(
	known []Tool, look func(name string) (string, error), has func(language.ID) bool,
) []Status {
	var merged []Tool
	var analyzers [][]string
	for _, tool := range known {
		at := slices.IndexFunc(merged, func(row Tool) bool { return row.Name == tool.Name })
		if at < 0 {
			merged = append(merged, Tool{Name: tool.Name, Languages: slices.Clone(tool.Languages)})
			analyzers = append(analyzers, nil)
			at = len(merged) - 1
		} else {
			merged[at].Languages = unionLanguages(merged[at].Languages, tool.Languages)
		}
		if !slices.Contains(analyzers[at], tool.Analyzer) {
			analyzers[at] = append(analyzers[at], tool.Analyzer)
		}
	}
	rows := make([]Status, 0, len(merged))
	for at, tool := range merged {
		row := probeRow(tool, look, has)
		row.Analyzers = analyzers[at]
		rows = append(rows, row)
	}
	return rows
}

func unionLanguages(left, right []language.ID) []language.ID {
	if len(left) == 0 || len(right) == 0 {
		return nil
	}
	for _, lang := range right {
		if !slices.Contains(left, lang) {
			left = append(left, lang)
		}
	}
	return left
}

func probeRow(
	tool Tool,
	look func(name string) (string, error),
	has func(language.ID) bool,
) Status {
	if !tool.Applies(has) {
		return Status{Name: tool.Name, NotApplicable: true, Languages: tool.Languages}
	}
	path, err := look(tool.Name)
	return Status{Name: tool.Name, Path: path, Found: err == nil}
}

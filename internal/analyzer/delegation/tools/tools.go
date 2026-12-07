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
	var rows []Status
	for _, tool := range known {
		at := slices.IndexFunc(rows, func(row Status) bool { return row.Name == tool.Name })
		if at < 0 {
			rows = append(rows, probeRow(tool, look, has))
			at = len(rows) - 1
		}
		if !slices.Contains(rows[at].Analyzers, tool.Analyzer) {
			rows[at].Analyzers = append(rows[at].Analyzers, tool.Analyzer)
		}
	}
	return rows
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

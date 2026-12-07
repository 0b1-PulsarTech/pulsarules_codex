package tools

import "slices"

type Tool struct {
	Name     string
	Analyzer string
}

type Status struct {
	Name      string
	Path      string
	Found     bool
	Analyzers []string
}

func Probe(known []Tool, look func(name string) (string, error)) []Status {
	var rows []Status
	for _, tool := range known {
		at := slices.IndexFunc(rows, func(row Status) bool { return row.Name == tool.Name })
		if at < 0 {
			path, err := look(tool.Name)
			rows = append(rows, Status{Name: tool.Name, Path: path, Found: err == nil})
			at = len(rows) - 1
		}
		if !slices.Contains(rows[at].Analyzers, tool.Analyzer) {
			rows[at].Analyzers = append(rows[at].Analyzers, tool.Analyzer)
		}
	}
	return rows
}

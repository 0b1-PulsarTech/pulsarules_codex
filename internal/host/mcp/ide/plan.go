package ide

import (
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

type Candidate struct {
	Name   string
	Reason string
}

type Plan struct {
	Path       string
	Candidates []Candidate
	raw        []byte
}

type claudeFile struct {
	Servers map[string]json.RawMessage `json:"mcpServers"`
}

func Build(path string, keep []string) (Plan, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // the user's own claude json, read-only.
	if os.IsNotExist(err) {
		return Plan{Path: path}, nil
	}
	if err != nil {
		return Plan{Path: path}, fmt.Errorf("read %q: %w", path, err)
	}
	plan := Plan{Path: path, raw: raw}
	if len(strings.TrimSpace(string(raw))) == 0 {
		return plan, nil
	}
	var file claudeFile
	if err = json.Unmarshal(raw, &file); err != nil {
		return Plan{Path: path}, fmt.Errorf("parse %q: %w", path, err)
	}
	for _, name := range slices.Sorted(maps.Keys(file.Servers)) {
		if slices.Contains(keep, name) {
			continue
		}
		if reason := Reason(name, file.Servers[name]); reason != "" {
			plan.Candidates = append(plan.Candidates, Candidate{Name: name, Reason: reason})
		}
	}
	return plan, nil
}

func (plan Plan) Format() string {
	var out strings.Builder
	for _, candidate := range plan.Candidates {
		fmt.Fprintf(&out, "%s reason=%s\n", Display(candidate.Name), candidate.Reason)
	}
	fmt.Fprintf(&out, "candidates=%d\n", len(plan.Candidates))
	return out.String()
}

func (plan Plan) Remedy() string {
	var out strings.Builder
	for _, candidate := range plan.Candidates {
		if !SafeName(candidate.Name) {
			out.WriteString("# " + SkipNote(candidate.Name) + "\n")
			continue
		}
		fmt.Fprintf(&out, "claude mcp remove --scope user -- %s\n", shellQuote(candidate.Name))
	}
	return out.String()
}
